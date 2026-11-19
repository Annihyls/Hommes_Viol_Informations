package routes

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	config "hvi_server/serverconfig"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func staticFilesInit(confmap config.ConfMappable) {
	staticDirPath := confmap.Get(config.StaticDirPath)
	http.HandleFunc("/css/", func(w http.ResponseWriter, r *http.Request) {
		cssFilePath := filepath.Join(staticDirPath, filepath.Clean(r.URL.Path))
		data, err := os.ReadFile(cssFilePath)
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		hash := sha256.Sum256(data)
		var sb strings.Builder
		sb.WriteString("\"")
		sb.WriteString(hex.EncodeToString(hash[:]))
		sb.WriteString("\"")
		etag := sb.String()
		w.Header().Set("ETag", etag)
		w.Header().Set("Cache-Control", "public, max-age=0, must-revalidate")
		if r.Header.Get("If-None-Match") == etag {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		http.ServeContent(w, r, filepath.Base(cssFilePath), time.Time{}, bytes.NewReader(data))
	})
}
