package database

import (
	"testing"
)

func TestInit(t *testing.T) {
	t.Run("must titi", func(t *testing.T) {
		toto := 1 + 1
		if toto != 2 {
			t.Error("must be 2")
		}
	})
}
