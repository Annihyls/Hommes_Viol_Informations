package database

type Instanciable interface {
	OpenConnection() error
	CloseConnection() error
}
