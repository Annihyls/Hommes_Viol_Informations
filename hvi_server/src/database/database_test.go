package database

import (
	"fmt"
	"testing"
)

var ShareState int = 0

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
		_, err = Init(mcm, ev, nil)
		if err == nil {
			t.Error("must fail")
		}
		_, err = Init(mcm, ev, nil)
		if err == nil {
			t.Error("must fail")
		}
		factory := func(config DBConfig) Instanciable {
			return &mockDBInstance{
				OpenConnectionErr:  nil,
				CloseConnectionErr: nil,
			}
		}
		_, err = Init(nil, ev, factory)
		if err == nil {
			t.Error("must fail")
		}

	})
	t.Run("must work", func(t *testing.T) {
		mcm := mockConfMap{}
		ev := mockVarMap{}
		factory := func(config DBConfig) Instanciable {
			return &mockDBInstance{
				OpenConnectionErr:  nil,
				CloseConnectionErr: nil,
			}
		}
		_, err := Init(mcm, ev, factory)
		if err != nil {
			t.Error("must work")
		}
	})
	t.Run("Must fail at iteration 1", func(t *testing.T) {
		mcm := mockConfMap{}
		ev := mockVarMap{}
		factory := func(config DBConfig) Instanciable {
			m1 := &mockDBInstance{
				OpenConnectionErr:  nil,
				CloseConnectionErr: nil,
			}
			m2 := &mockDBInstance{
				OpenConnectionErr:  fmt.Errorf("Error!"),
				CloseConnectionErr: nil,
			}
			if ShareState == 0 {
				ShareState = 1
				return m1
			}
			return m2

		}
		_, err := Init(mcm, ev, factory)
		if err == nil {
			t.Error("must fail")
		}
	})
	t.Run("Must fail at iteration 1 with closeError", func(t *testing.T) {
		mcm := mockConfMap{}
		ev := mockVarMap{}
		factory := func(config DBConfig) Instanciable {
			m1 := &mockDBInstance{
				OpenConnectionErr:  nil,
				CloseConnectionErr: nil,
			}
			m2 := &mockDBInstance{
				OpenConnectionErr:  nil,
				CloseConnectionErr: fmt.Errorf("Error!"),
			}
			m3 := &mockDBInstance{
				OpenConnectionErr:  fmt.Errorf("Error!"),
				CloseConnectionErr: nil,
			}
			if ShareState == 0 {
				ShareState = 1
				return m1
			}
			if ShareState == 1 {
				ShareState = 2
				return m2
			}
			return m3

		}
		_, err := Init(mcm, ev, factory)
		if err == nil {
			t.Error("must fail")
		}
	})
}
