package httputils

import "fmt"

type Etag struct {
	content string
}

func hashFNV1A(datas []byte) uint64 {
	var hash uint64 = 14695981039346656037
	for i := range len(datas) {
		hash ^= uint64(datas[i])
		hash *= 1099511628211
	}
	return hash
}

func CreateEtag(datas []byte) Etag {
	return Etag{
		content: fmt.Sprintf("\"%v\"", hashFNV1A(datas)),
	}
}

func (e Etag) ToString() string {
	return e.content
}

func (e Etag) EqualsTo(etagStr string) bool {
	return etagStr == e.content
}
