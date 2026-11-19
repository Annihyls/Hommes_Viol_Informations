package database

import (
	"fmt"
	"testing"
)

var mockIterator int = 0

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
	t.Run("must fail if dbInstance fail to open", func(t *testing.T) {
		mcm := mockConfMap{}
		ev := mockVarMap{}
		factory := func(config DBConfig) Instanciable {
			return &mockDBInstance{
				OpenConnectionErr:  fmt.Errorf("open error"),
				CloseConnectionErr: nil,
			}

		}
		_, err := Init(mcm, ev, factory)
		if err == nil {
			t.Error("must fail")
		}
	})
	t.Run("must fail if dbInstance fail to open at iteration with closeError for one openend instance", func(t *testing.T) {
		mcm := mockConfMap{}
		ev := mockVarMap{}
		factory := func(config DBConfig) Instanciable {
			m1 := &mockDBInstance{
				OpenConnectionErr:  nil,
				CloseConnectionErr: fmt.Errorf("open error"),
			}
			m2 := &mockDBInstance{
				OpenConnectionErr:  fmt.Errorf("close error"),
				CloseConnectionErr: nil,
			}
			if mockIterator == 0 {
				mockIterator++
				return m1
			}
			return m2

		}
		mockIterator = 0
		_, err := Init(mcm, ev, factory)
		mockIterator = 0
		if err == nil {
			t.Error("must fail")
		}
	})
	t.Run("must success otherwise", func(t *testing.T) {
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
			t.Error("must success")
		}
	})
}

func TestClose(t *testing.T) {
	t.Run("must fail if instances is nil", func(t *testing.T) {
		err := Close(nil)
		if err == nil {
			t.Error("must fail")
		}
	})
	t.Run("must fail if instances number is not exactly 3", func(t *testing.T) {
		instances := make([]Instanciable, 2)
		err := Close(instances)
		if err == nil {
			t.Error("must fail")
		}
	})
	t.Run("must success if instances are not instancied", func(t *testing.T) {
		instances := make([]Instanciable, 3)
		err := Close(instances)
		if err != nil {
			t.Error("must fail")
		}
	})
	t.Run("must fail if one opened instance fail to close", func(t *testing.T) {
		instances := make([]Instanciable, 3)
		for i := range instances {
			instances[i] = &mockDBInstance{
				OpenConnectionErr:  nil,
				CloseConnectionErr: fmt.Errorf("close error"),
			}
		}
		err := Close(instances)
		if err == nil {
			t.Error("must fail")
		}
	})
	t.Run("must success and close opened instances", func(t *testing.T) {
		instances := make([]Instanciable, 3)
		for i := range instances {
			instances[i] = &mockDBInstance{
				OpenConnectionErr:  nil,
				CloseConnectionErr: nil,
			}
		}
		err := Close(instances)
		if err != nil {
			t.Error("must success")
		}
	})
}
