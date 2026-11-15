package database

import (
	config "hvi_server/serverconfig"
	"testing"
)

func TestInit(t *testing.T) {
	t.Run("must titi", func(t *testing.T) {
		mcm := mockConfMap{
			content: map[config.Key]string{
				config.ServerHost: "titi",
			},
		}
		if mcm.Get(config.ServerHost) == "toto" {
			t.Error("NOOOOO")
		}
	})
}
