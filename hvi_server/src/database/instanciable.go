package db

import "database/sql"

type Instanciable interface {
	OpenConnection() error
	QuerySQL(query string, args ...any) (*sql.Rows, error)
	CloseConnection() error
}
