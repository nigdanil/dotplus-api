package api

import (
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"dotplus-api/internal/dotplus"
	"dotplus-api/internal/model"
	"dotplus-api/internal/util"
)

type Server struct {
	cfg  Config
	sem  chan struct{}
	logs *ringLog
	errs *ringLog
}

func NewServer(cfg Config) *Server {
	logCap := cfg.LogCapacity
	if logCap <= 0 {
		logCap = 500
	}
	errCap := cfg.ErrorCapacity
	if errCap <= 0 {
		errCap = 200
	}
	return &Server{
		cfg:  cfg,
		sem:  make(chan struct{}, cfg.MaxConcurrency),
		logs: newRingLog(logCap),
		errs: newRingLog(errCap),
	}
}

func (s *Server) Router() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", s.health)
	mux.HandleFunc("/render", s.render)
	mux.HandleFunc("/logs", s.logsHandler)
	mux.HandleFunc("/errors", s.errorsHandler)

	// middleware chain: headers -> audit/auth/logging -> routes
	h := http.Handler(mux)
	h = withAuditAndAuth(s, h)
	h = withHeaders(h)
	return h
}

func (s *Server) logsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"items": s.logs.List(parseLimit(r, 200, 2000)),
	})
}

func (s *Server) errorsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"items": s.errs.List(parseLimit(r, 200, 2000)),
	})
}

func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

func (s *Server) render(w http.ResponseWriter, r *http.Request) {
	// concurrency gate
	select {
	case s.sem <- struct{}{}:
		defer func() { <-s.sem }()
	default:
		http.Error(w, "too busy", http.StatusTooManyRequests)
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	maxBytes := int64(s.cfg.MaxUploadMB) * 1024 * 1024
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)

	if err := r.ParseMultipartForm(maxBytes); err != nil {
		http.Error(w, "invalid multipart or too large", http.StatusRequestEntityTooLarge)
		return
	}

	optsRaw := r.FormValue("options")
	if strings.TrimSpace(optsRaw) == "" {
		http.Error(w, "options is required", http.StatusBadRequest)
		return
	}

	var opts model.Options
	if err := json.Unmarshal([]byte(optsRaw), &opts); err != nil {
		http.Error(w, "options must be valid json", http.StatusBadRequest)
		return
	}

	if err := normalizeAndValidate(&opts); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	csvFile, csvHeader, err := r.FormFile("csv")
	if err != nil {
		http.Error(w, "csv file is required", http.StatusBadRequest)
		return
	}
	defer csvFile.Close()

	logoFile, logoHeader, _ := r.FormFile("logo")
	if logoFile != nil {
		defer logoFile.Close()
	}

	tmpDir, err := os.MkdirTemp("", "dotplus_")
	if err != nil {
		http.Error(w, "failed to create temp dir", http.StatusInternalServerError)
		return
	}
	defer os.RemoveAll(tmpDir)

	csvPath := filepath.Join(tmpDir, util.SafeName(csvHeader.Filename, "input.csv"))
	if err := saveToFile(csvFile, csvPath); err != nil {
		http.Error(w, "failed to save csv", http.StatusInternalServerError)
		return
	}

	var logoPath string
	if logoFile != nil && logoHeader != nil {
		logoPath = filepath.Join(tmpDir, util.SafeName(logoHeader.Filename, "logo.bin"))
		if err := saveToFile(logoFile, logoPath); err != nil {
			http.Error(w, "failed to save logo", http.StatusInternalServerError)
			return
		}
	}

	outDir := filepath.Join(tmpDir, "out")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		http.Error(w, "failed to create out dir", http.StatusInternalServerError)
		return
	}

	run := dotplus.Runner{
		BinPath: s.cfg.DotplusBin,
	}
	if err := run.Execute(r.Context(), opts, csvPath, outDir, logoPath); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// respond
	if opts.Output == "zip" {
		zipPath := filepath.Join(tmpDir, "result.zip")
		if err := util.ZipFolder(outDir, zipPath); err != nil {
			http.Error(w, "failed to zip output", http.StatusInternalServerError)
			return
		}
		util.SendFile(w, r, zipPath, "application/zip", "result.zip")
		return
	}

	// output=file: найти свежий файл нужного формата
	ext := "." + opts.Format
	filePath, err := util.FindNewestByExt(outDir, ext)
	if err != nil {
		// fallback: любой файл
		filePath, err2 := util.FindNewestAnyFile(outDir)
		if err2 != nil {
			http.Error(w, "no output produced", http.StatusInternalServerError)
			return
		}
		util.SendFile(w, r, filePath, util.GuessContentType(filePath), filepath.Base(filePath))

		return
	}

	util.SendFile(w, r, filePath, util.GuessContentType(filePath), filepath.Base(filePath))

}

func normalizeAndValidate(o *model.Options) error {
	o.Mode = strings.TrimSpace(o.Mode)
	if o.Mode != "qr" && o.Mode != "barcode" {
		return util.Err("mode must be 'qr' or 'barcode'")
	}

	o.Output = strings.TrimSpace(o.Output)
	if o.Output == "" {
		o.Output = "file"
	}
	if o.Output != "file" && o.Output != "zip" {
		return util.Err("output must be 'file' or 'zip'")
	}

	o.Format = strings.ToLower(strings.TrimSpace(o.Format))
	if o.Format == "" {
		o.Format = "png"
	}
	if o.Format != "png" && o.Format != "pdf" {
		return util.Err("format must be 'png' or 'pdf'")
	}

	if o.Cols <= 0 {
		o.Cols = 3
	}
	if o.Rows <= 0 {
		o.Rows = 3
	}
	return nil
}

func saveToFile(src multipart.File, dstPath string) error {
	f, err := os.Create(dstPath)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = io.Copy(f, src)
	return err
}
