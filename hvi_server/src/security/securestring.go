package security

import (
	"runtime"
	"strings"
)

type SecureString struct {
	content   []byte
	destroyed bool
}

func NewSecureString(str string) *SecureString {
	var content []byte
	if len(strings.TrimSpace(str)) == 0 {
		content = nil
	} else {
		content = []byte(str)
	}
	return &SecureString{
		content:   content,
		destroyed: false,
	}
}

func (sstr *SecureString) IsEmpty() bool {
	if sstr.destroyed || sstr.content == nil {
		return true
	}
	return false
}

func (sstr *SecureString) GetContent() []byte {
	if sstr.destroyed || sstr.content == nil {
		return nil
	}
	return sstr.content
}

func (sstr *SecureString) Destroy() {
	if sstr.content == nil {
		sstr.destroyed = true
		return
	}
	for i := range sstr.content {
		sstr.content[i] = 0
	}
	runtime.KeepAlive(sstr.content)
	sstr.content = nil
	sstr.destroyed = true
}
