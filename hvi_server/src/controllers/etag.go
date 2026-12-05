package controllers

import "fmt"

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
