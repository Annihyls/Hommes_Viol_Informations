package config

import (
	"errors"
	env "hvi_server/environnement"
	"hvi_server/testutils/mock"
	"testing"
)

func TestLoad(t *testing.T) {
	t.Run("must fail if one or more parameter is nil", func(t *testing.T) {
		_, err := Load(nil, nil, nil)
		if err == nil {
			t.Error("must fail")
		}
		m := &mock.ConfFile{}
		_, err = Load(m, nil, nil)
		if err == nil {
			t.Error("must fail")
		}
		ev := mock.NewVarMap()
		_, err = Load(nil, ev, nil)
		if err == nil {
			t.Error("must fail")
		}
		_, err = Load(m, ev, nil)
		if err == nil {
			t.Error("must fail")
		}
		lgr := mock.NewHVILogger()
		_, err = Load(nil, nil, lgr)
		if err == nil {
			t.Error("must fail")
		}
		_, err = Load(nil, ev, lgr)
		if err == nil {
			t.Error("must fail")
		}
		_, err = Load(m, nil, lgr)
		if err == nil {
			t.Error("must fail")
		}
	})
	t.Run("must fail when open file failed", func(t *testing.T) {
		m := &mock.ConfFile{
			OpenErr: errors.New("cannot open file"),
		}
		ev := mock.NewVarMap()
		lgr := mock.NewHVILogger()
		_, err := Load(m, ev, lgr)
		if err == nil {
			t.Error("must fail")
		}
	})

	t.Run("must fail with readline error", func(t *testing.T) {
		m := &mock.ConfFile{
			ReadLineIteration: 0,
			ReadLineStr:       []string{""},
			ReadLineErr:       errors.New("cannot close file"),
		}
		ev := mock.NewVarMap()
		lgr := mock.NewHVILogger()
		_, err := Load(m, ev, lgr)
		if err == nil {
			t.Error("must fail")
		}
	})

	t.Run("must fail with parsing error", func(t *testing.T) {
		m := &mock.ConfFile{
			ReadLineIteration: 0,
			ReadLineStr:       []string{"toto tata"},
		}
		ev := mock.NewVarMap()
		lgr := mock.NewHVILogger()
		_, err := Load(m, ev, lgr)
		if err == nil {
			t.Error("must fail")
		}
	})

	t.Run("must success if file is correctly formatted", func(t *testing.T) {
		rlStrs := []string{
			"#comment",
			"",
			"config=toto",
		}

		m := &mock.ConfFile{
			ReadLineIteration: 0,
			ReadLineStr:       rlStrs,
		}
		ev := mock.NewVarMap()
		ev.Set(env.HVIServerConfiguration, "toto")
		lgr := mock.NewHVILogger()
		_, err := Load(m, ev, lgr)
		if err != nil {
			t.Error("must succeed")
		}
	})
}

func TestConfigGet(t *testing.T) {
	dbHost := "dbhost"
	dbPort := "dbport"
	dbName := "dbname"
	pathTmpl := "/test/path/templates"
	pathStic := "/test/path2/static"

	rlStrs := []string{
		string(DatabaseHost) + " = " + dbHost,
		string(DatabasePort) + " = " + dbPort,
		string(DatabaseName) + " = " + dbName,
		string(TemplateDirPath) + " = " + pathTmpl,
		string(StaticDirPath) + " = " + pathStic,
	}

	m := &mock.ConfFile{
		ReadLineIteration: 0,
		ReadLineStr:       rlStrs,
	}
	ev := mock.NewVarMap()
	ev.Set(env.HVIServerConfiguration, "toto")
	lgr := mock.NewHVILogger()
	config, err := Load(m, ev, lgr)
	if err != nil {
		t.Error("must succeed")
	}

	if config.Get(DatabaseHost) != dbHost {
		t.Errorf("must be equal to %s", dbHost)
	}

	if config.Get(DatabasePort) != dbPort {
		t.Errorf("must be equal to %s", dbPort)
	}

	if config.Get(DatabaseName) != dbName {
		t.Errorf("must be equal to %s", dbName)
	}

	if config.Get(TemplateDirPath) != pathTmpl {
		t.Errorf("must be equal to %s", pathTmpl)
	}

	if config.Get(StaticDirPath) != pathStic {
		t.Errorf("must be equal to %s", pathStic)
	}
}
