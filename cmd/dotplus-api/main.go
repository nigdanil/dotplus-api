package main

import (
	"log"
	"net/http"
	"time"

	"dotplus-api/internal/api"
	"dotplus-api/internal/util"
)

func main() {
	port := util.Getenv("APP_PORT", "8787")

	keysRaw := util.Getenv("API_KEYS", "")
	keyMap := api.ParseAPIKeys(keysRaw)
	authEnabled := util.GetenvBool("AUTH_ENABLED", len(keyMap) > 0)

	cfg := api.Config{
		DotplusBin:     util.Getenv("DOTPLUS_BIN", "dotplus-cli"),
		MaxUploadMB:    util.GetenvInt("MAX_UPLOAD_MB", 25),
		MaxConcurrency: util.GetenvInt("MAX_CONCURRENCY", 2),

		APIKeys:           keyMap,
		AuthEnabled:       authEnabled,
		LogCapacity:       util.GetenvInt("LOG_CAPACITY", 500),
		ErrorCapacity:     util.GetenvInt("ERROR_CAPACITY", 200),
		TrustProxyHeaders: util.GetenvBool("TRUST_PROXY_HEADERS", false),
	}

	srv := api.NewServer(cfg)

	httpServer := &http.Server{
		Addr:              ":" + port,
		Handler:           srv.Router(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	log.Printf("dotplus-api listening on :%s | dotplus=%s | maxMB=%d | maxConc=%d | auth=%v | keys=%d",
		port, cfg.DotplusBin, cfg.MaxUploadMB, cfg.MaxConcurrency, cfg.AuthEnabled, len(cfg.APIKeys))

	log.Fatal(httpServer.ListenAndServe())
}
