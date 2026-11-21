package controllers

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"
)

func CalculateEtag(datas []byte) string {
	hash := sha256.Sum256(datas)
	var sb strings.Builder
	sb.WriteString("\"")
	sb.WriteString(hex.EncodeToString(hash[:]))
	sb.WriteString("\"")
	return sb.String()
}

func writeEtagInHeader(w http.ResponseWriter, etag string) {
	w.Header().Set("ETag", etag)
	/*
	   ci dessous a utiliser pour les ressources publique (CSS, images, etc...)
	   w.Header().Set("Cache-Control", "public, max-age=0, must-revalidate")
	*/
	w.Header().Set("Cache-Control", "private, no-cache")
}
