package httputils

import (
	"strings"
	"testing"
)

func TestCreateEtag(t *testing.T) {
	t.Run("must create etag", func(t *testing.T) {
		etag := CreateEtag([]byte{'t', 'e', 's', 't'})
		if strings.TrimSpace(etag.content) == "" {
			t.Error("must create etag")
		}
	})
}

func TestToString(t *testing.T) {
	t.Run("strings must be equals", func(t *testing.T) {
		etag := CreateEtag([]byte{'t', 'e', 's', 't'})
		if etag.ToString() != "\"18007334074686647077\"" {
			t.Errorf("expected \"18007334074686647077\"; have %s", etag.ToString())
		}
	})
}

func TestEqualsTo(t *testing.T) {
	t.Run("must be equals", func(t *testing.T) {
		etag := CreateEtag([]byte{'t', 'o', 't', 'o'})
		if !etag.EqualsTo("\"3455652823850600365\"") {
			t.Errorf("expected \"3455652823850600365\"; have %s", etag.ToString())
		}
	})
}
