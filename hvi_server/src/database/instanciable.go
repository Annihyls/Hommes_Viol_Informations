package db

type Instanciable interface {
	OpenConnection() error
	CloseConnection() error
}
