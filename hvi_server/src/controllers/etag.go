package controllers

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"
)

type ResourceType int

const (
	CSS ResourceType = iota
	HTML
	Image
)

func CalculateEtag(datas []byte) string {
	hash := sha256.Sum256(datas)
	var sb strings.Builder
	sb.WriteString("\"")
	sb.WriteString(hex.EncodeToString(hash[:]))
	sb.WriteString("\"")
	return sb.String()
}

func writeEtagInHeader(w http.ResponseWriter, etag string, rt ResourceType) {
	w.Header().Set("ETag", etag)
	switch rt {
	case HTML:
		w.Header().Set("Cache-Control", "private, no-cache")
	default:
		w.Header().Set("Cache-Control", "public, max-age=0, must-revalidate")
	}

}
