package database

type Instanciable interface {
	OpenDBConnection() error
	CloseDBConnection() error
}
