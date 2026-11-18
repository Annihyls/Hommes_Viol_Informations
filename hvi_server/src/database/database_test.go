package database

import (
	"testing"
)

func TestInit(t *testing.T) {
	t.Run("must fail if one or more parameter is nil", func(t *testing.T) {
		_, err := Init(nil, nil, nil, nil)
		if err == nil {
			t.Error("must fail")
		}
		mcm := mockConfMap{}
		_, err = Init(mcm, nil, nil, nil)
		if err == nil {
			t.Error("must fail")
		}
		ev := mockVarMap{}
		_, err = Init(mcm, ev, nil, nil)
		if err == nil {
			t.Error("must fail")
		}
		lgr := mockHVILogger{}
		_, err = Init(mcm, ev, lgr, nil)
		if err == nil {
			t.Error("must fail")
		}
		factory := func(config DBConfig) Instanciable {
			return &mockDBInstance{
				OpenConnectionErr:  nil,
				CloseConnectionErr: nil,
			}
		}
		_, err = Init(nil, ev, lgr, factory)
		if err == nil {
			t.Error("must fail")
		}

	})
	t.Run("must work", func(t *testing.T) {
		mcm := mockConfMap{}
		ev := mockVarMap{}
		lgr := mockHVILogger{}
		factory := func(config DBConfig) Instanciable {
			return &mockDBInstance{
				OpenConnectionErr:  nil,
				CloseConnectionErr: nil,
			}
		}
		_, err := Init(mcm, ev, lgr, factory)
		if err != nil {
			t.Error("must work")
		}
	})
}
