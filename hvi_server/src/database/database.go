// Package database implement connections and
package database

import (
	"errors"
	"fmt"
	env "hvi_server/environnement"
	"hvi_server/security"
	config "hvi_server/serverconfig"
	"hvi_server/utils/logger"
)

type UserType int

const MaxUserType = 3
const (
	EXTERNAL UserType = iota
	INTERNAL
	POSTGRES
)

type DBConfig struct {
	UserType     UserType
	DatabaseName string
	Host         string
	Port         string
	Login        string
	Password     security.SecureString
}

var userTypeName = map[UserType]string{
	EXTERNAL: "External user",
	INTERNAL: "Internal user",
	POSTGRES: "Postgres user",
}

func getCredentials(envVariables env.VarMappable, userType UserType) (string, security.SecureString) {
	var login string
	var password security.SecureString
	switch userType {
	case POSTGRES:
		login = envVariables.Get(env.UserPostgresLogin)
		password = envVariables.SecureGet(env.UserPostgresPassword)
	case INTERNAL:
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

type DBInstanceFactory func(DBConfig) Instanciable

func Init(
	serverconf config.ConfMappable,
	envVariables env.VarMappable,
	hviLog logger.Loggable,
	dbFactory DBInstanceFactory,
) ([]Instanciable, error) {
	if serverconf == nil {
		return nil, fmt.Errorf("server configuration is nil")
	}
	if envVariables == nil {
		return nil, fmt.Errorf("environnement variables is nil")
	}
	if hviLog == nil {
		return nil, fmt.Errorf("hviLog is nil")
	}
	if dbFactory == nil {
		return nil, fmt.Errorf("dbFactory is nil")
	}
	instances := make([]Instanciable, MaxUserType)
	for i := range MaxUserType {
		userType := UserType(i)
		dbConfig := createDBConfig(serverconf, envVariables, userType)
		instances[i] = dbFactory(dbConfig)
		err := instances[i].OpenConnection()
		if err != nil {
			for j := i; j > 0; j-- {
				errFatal := instances[i].CloseConnection()
				if errFatal != nil {
					hviLog.Fatal("Fail to close connection for %s: %v",
						userTypeName[UserType(j)], errFatal)
				}
			}
			return instances, fmt.Errorf("%s: %w", userTypeName[userType], err)
		}
	}
	return instances, nil
}

func Close(instances []Instanciable) error {
	var errs []error
	for i := range MaxUserType {
		err := instances[i].CloseConnection()
		if err != nil {
			errs = append(errs, fmt.Errorf("%s : %w", userTypeName[UserType(i)], err))
		}
	}
	return errors.Join(errs...)
}
