package database

import (
	"testing"
)

func TestInit(t *testing.T) {
	t.Run("must fail if one or more parameter is nil", func(t *testing.T) {
		_, err := Init(nil, nil, nil)
		if err == nil {
			t.Error("must fail")
		}
		mcm := mockConfMap{}
		_, err = Init(mcm, nil, nil)
		if err == nil {
			t.Error("must fail")
		}
		ev := mockVarMap{}
		_, err = Init(nil, ev, nil)
		if err == nil {
			t.Error("must fail")
		}
		_, err = Init(mcm, ev, nil)
		if err == nil {
			t.Error("must fail")
		}
		lgr := mockHVILogger{}
		_, err = Init(nil, nil, lgr)
		if err == nil {
			t.Error("must fail")
		}
		_, err = Init(nil, ev, lgr)
		if err == nil {
			t.Error("must fail")
		}
		_, err = Init(mcm, nil, lgr)
		if err == nil {
			t.Error("must fail")
		}
	})
	t.Run("must work", func(t *testing.T) {
		mcm := mockConfMap{}
		ev := mockVarMap{}
		lgr := mockHVILogger{}
		_, err := Init(mcm, ev, lgr)
		if err != nil {
			t.Error("must")
		}
	})
}
