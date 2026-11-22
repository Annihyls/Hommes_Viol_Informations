// Package db implement connections and
package db

import (
	"database/sql"
	"errors"
	"fmt"
	env "hvi_server/environnement"
	"hvi_server/security"
	config "hvi_server/serverconfig"
)

type UserType int

const MaxUserType = 3
const (
	External UserType = iota
	Internal
	Postgres
)

type DBConfig struct {
	UserType     UserType
	DatabaseName string
	Host         string
	Port         string
	Login        string
	Password     *security.SecureString
}

var userTypeName = map[UserType]string{
	External: "External user",
	Internal: "Internal user",
	Postgres: "Postgres user",
}

type Instances struct {
	entries           [MaxUserType]Instanciable
	dbInstanceFactory func(DBConfig) Instanciable
}

func getCredentials(envVariables env.VarMappable, userType UserType) (string, *security.SecureString) {
	var login string
	var password *security.SecureString
	switch userType {
	case Postgres:
		login = envVariables.Get(env.UserPostgresLogin)
		password = envVariables.SecureGet(env.UserPostgresPassword)
	case Internal:
		login = envVariables.Get(env.UserInternalLogin)
		password = envVariables.SecureGet(env.UserInternalPassword)
	default:
		login = envVariables.Get(env.UserExternalLogin)
		password = envVariables.SecureGet(env.UserExternalPassword)
	}
	return login, password
}

func createDBConfig(confmap config.ConfMappable, envVariables env.VarMappable, userType UserType) DBConfig {
	login, password := getCredentials(envVariables, userType)
	dbCoCfg := DBConfig{
		UserType:     userType,
		Host:         confmap.Get(config.DatabaseHost),
		Port:         confmap.Get(config.DatabasePort),
		DatabaseName: confmap.Get(config.DatabaseName),
		Login:        login,
		Password:     password,
	}
	return dbCoCfg
}

func CreateInstances(
	serverconf config.ConfMappable,
	envVariables env.VarMappable,
	dbInstanceFactory func(DBConfig) Instanciable,
) (Instances, error) {
	instances := Instances{
		dbInstanceFactory: dbInstanceFactory,
	}
	if serverconf == nil {
		return instances, fmt.Errorf("server configuration is nil")
	}
	if envVariables == nil {
		return instances, fmt.Errorf("environnement variables is nil")
	}
	if dbInstanceFactory == nil {
		return instances, fmt.Errorf("dbFactory is nil")
	}
	for i := range instances.entries {
		userType := UserType(i)
		dbConfig := createDBConfig(serverconf, envVariables, userType)
		instances.entries[i] = instances.dbInstanceFactory(dbConfig)
		err := instances.entries[i].OpenConnection()
		if err != nil {
			var errFatals []error
			for j := i - 1; j >= 0; j-- {
				errFatal := instances.entries[j].CloseConnection()
				if errFatal != nil {
					errFatals = append(errFatals, fmt.Errorf("fail to close connection for %s: %v",
						userTypeName[UserType(j)], errFatal))
				}
			}
			return instances, fmt.Errorf("%s: %w %w", userTypeName[userType], err, errors.Join(errFatals...))
		}
	}
	return instances, nil
}

func closeInstance(instance Instanciable, userType UserType) error {
	err := instance.CloseConnection()
	if err != nil {
		return fmt.Errorf("%s : %w", userTypeName[userType], err)
	}
	return nil
}

func (instances *Instances) Close() error {
	var errs []error
	for i := range instances.entries {
		if instances.entries[i] != nil {
			closeErr := closeInstance(instances.entries[i], UserType(i))
			if closeErr != nil {
				errs = append(errs, closeErr)
			}
		}
	}
	return errors.Join(errs...)
}

func (instances Instances) QuerySQLAsAdmin(str string, args ...any) (*sql.Rows, error) {
	return instances.entries[Postgres].QuerySQL(str, args...)
}

func (instances Instances) QuerySQLAsInternal(str string, args ...any) (*sql.Rows, error) {
	return instances.entries[Internal].QuerySQL(str, args...)
}

func (instances Instances) QuerySQLAsExternal(str string, args ...any) (*sql.Rows, error) {
	return instances.entries[External].QuerySQL(str, args...)
}
