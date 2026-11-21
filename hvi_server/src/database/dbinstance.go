package db

import (
	"database/sql"
	"fmt"
	"hvi_server/security"
	"time"

	_ "github.com/lib/pq"
)

const connectionStr string = "host=%s port=%s user=%s password=%s dbname=%s sslmode=disable"

type DBInstance struct {
	config       DBConfig
	dbConnection *sql.DB
}

func NewDBInstance(dbConfig DBConfig) *DBInstance {
	return &DBInstance{
		config:       dbConfig,
		dbConnection: nil,
	}
}

func (inst *DBInstance) OpenConnection() error {
	strConnection := fmt.Sprintf(connectionStr,
		inst.config.Host, inst.config.Port, inst.config.Login,
		security.GetSecureStringContent(&inst.config.Password),
		inst.config.DatabaseName)
	security.DestroySecureString(&inst.config.Password)
	var err error
	inst.dbConnection, err = sql.Open("postgres", strConnection)
	if err != nil {
		return fmt.Errorf("fail to open database connection: %w", err)
	}
	err = inst.dbConnection.Ping()
	if err != nil {
		inst.CloseConnection()
		return fmt.Errorf("fail to ping database: %w", err)
	}
	inst.dbConnection.SetConnMaxLifetime(time.Minute * 5)
	inst.dbConnection.SetConnMaxIdleTime(time.Minute * 5)
	inst.dbConnection.SetMaxIdleConns(20)
	inst.dbConnection.SetMaxOpenConns(10)
	return nil
}

func (inst *DBInstance) QuerySQL(query string, args ...any) (*sql.Rows, error) {
	return inst.dbConnection.Query(query, args...)
}

func (inst *DBInstance) CloseConnection() error {
	err := inst.dbConnection.Close()
	if err != nil {
		return fmt.Errorf("error closing database : %w", err)
	}
	return nil
}
