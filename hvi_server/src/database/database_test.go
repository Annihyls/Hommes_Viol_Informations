package db

import (
	"fmt"
	"testing"
)

var mockIterator int = 0

func TestCreateInstances(t *testing.T) {
	t.Run("must fail if one or more parameter is nil", func(t *testing.T) {
		_, err := CreateInstances(nil, nil, nil)
		if err == nil {
			t.Error("must fail")
		}
		mcm := mockConfMap{}
		_, err = CreateInstances(mcm, nil, nil)
		if err == nil {
			t.Error("must fail")
		}
		ev := mockVarMap{}
		_, err = CreateInstances(mcm, ev, nil)
		if err == nil {
			t.Error("must fail")
		}
		factory := func(config DBConfig) Instanciable {
			return &mockDBInstance{
				OpenConnectionErr:  nil,
				CloseConnectionErr: nil,
			}
		}
		_, err = CreateInstances(nil, ev, factory)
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
		_, err := CreateInstances(mcm, ev, factory)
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
		_, err := CreateInstances(mcm, ev, factory)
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
		_, err := CreateInstances(mcm, ev, factory)
		if err != nil {
			t.Error("must success")
		}
	})
}

func TestClose(t *testing.T) {
	t.Run("must fail if one opened instance fail to close", func(t *testing.T) {
		mcm := mockConfMap{}
		ev := mockVarMap{}
		factory := func(config DBConfig) Instanciable {
			return &mockDBInstance{
				OpenConnectionErr:  nil,
				CloseConnectionErr: fmt.Errorf("close error"),
			}
		}
		instances, err := CreateInstances(mcm, ev, factory)
		if err != nil {
			t.Error("must success")
		}
		err = instances.Close()
		if err == nil {
			t.Error("must fail")
		}
	})
	t.Run("must success and close opened instances", func(t *testing.T) {
		mcm := mockConfMap{}
		ev := mockVarMap{}
		factory := func(config DBConfig) Instanciable {
			return &mockDBInstance{
				OpenConnectionErr:  nil,
				CloseConnectionErr: nil,
			}
		}
		instances, err := CreateInstances(mcm, ev, factory)
		if err != nil {
			t.Error("must success")
		}
		err = instances.Close()
		if err != nil {
			t.Error("must fail")
		}
	})
}
