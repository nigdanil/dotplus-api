package util

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

func SafeName(name, fallback string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return fallback
	}
	name = filepath.Base(name)
	name = strings.ReplaceAll(name, "..", "")
	return name
}

func GuessContentType(path string) string {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".pdf":
		return "application/pdf"
	case ".zip":
		return "application/zip"
	default:
		return "application/octet-stream"
	}
}

func SendFile(w http.ResponseWriter, r *http.Request, path, contentType, filename string) {
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	http.ServeFile(w, r, path)
}
func FindNewestByExt(root, ext string) (string, error) {
	type fi struct {
		path string
		mt   time.Time
	}
	var files []fi

	_ = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info == nil || info.IsDir() {
			return nil
		}
		if strings.EqualFold(filepath.Ext(info.Name()), ext) {
			files = append(files, fi{path: path, mt: info.ModTime()})
		}
		return nil
	})

	if len(files) == 0 {
		return "", errors.New("not found")
	}
	sort.Slice(files, func(i, j int) bool { return files[i].mt.After(files[j].mt) })
	return files[0].path, nil
}

func FindNewestAnyFile(root string) (string, error) {
	type fi struct {
		path string
		mt   time.Time
	}
	var files []fi

	_ = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info == nil || info.IsDir() {
			return nil
		}
		files = append(files, fi{path: path, mt: info.ModTime()})
		return nil
	})
	if len(files) == 0 {
		return "", errors.New("not found")
	}
	sort.Slice(files, func(i, j int) bool { return files[i].mt.After(files[j].mt) })
	return files[0].path, nil
}

type simpleErr string

func (e simpleErr) Error() string { return string(e) }

func Err(msg string) error { return simpleErr(msg) }
