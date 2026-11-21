package db

import "database/sql"

type mockDBInstance struct {
	OpenConnectionErr  error
	QuerySQLRows       *sql.Rows
	QuerySQLError      error
	CloseConnectionErr error
}

func (m *mockDBInstance) OpenConnection() error {
	return m.OpenConnectionErr
}

func (m *mockDBInstance) QuerySQL(query string, args ...any) (*sql.Rows, error) {
	return m.QuerySQLRows, m.QuerySQLError
}

func (m *mockDBInstance) CloseConnection() error {
	return m.CloseConnectionErr
}
