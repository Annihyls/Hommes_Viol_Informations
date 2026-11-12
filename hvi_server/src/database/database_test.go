package database

import (
	env "hvi_server/environnement"
	"hvi_server/testutils/mock"

	"testing"
)

func TestInit(t *testing.T) {
	t.Run("must titi", func(t *testing.T) {
		ev := mock.NewVarMap()
		ev.Set(env.HVIServerConfiguration, "toto")

	})
}
