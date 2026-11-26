package controllers

import (
	"fmt"
	"net/http"
)

type ResourceType int

const (
	CSS ResourceType = iota
	HTML
	Image
)

func hashFNV1A(datas []byte) uint64 {
	var hash uint64 = 14695981039346656037
	for i := range len(datas) {
		hash ^= uint64(datas[i])
		hash *= 1099511628211
	}
	return hash
}

func CalculateEtag(datas []byte) string {
	hash := hashFNV1A(datas)
	return fmt.Sprintf("\"%v\"", hash)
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
