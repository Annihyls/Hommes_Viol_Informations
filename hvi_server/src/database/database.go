// Package database implement connections and
package database

import (
	"errors"
	"fmt"
	env "hvi_server/environnement"
	config "hvi_server/serverconfig"
	"hvi_server/utils/logger"
)

var userTypeName = map[UserType]string{
	EXTERNAL: "External user",
	INTERNAL: "Internal user",
	POSTGRES: "Postgres user",
}

func createInstances(dbConfigs []DBConfig, hviLog logger.Loggable) ([]Instanciable, error) {
	instances := make([]Instanciable, MaxUserType)
	for i := range MaxUserType {
		instances[i] = NewDBInstance(dbConfigs[i])
		err := instances[i].OpenConnection()
		if err != nil {
			for j := i - 1; i >= 0; j-- {
				errfatal := instances[j].CloseConnection()
				if errfatal != nil {
					hviLog.Fatal(
						"Fail to close connection for %s: %v",
						userTypeName[UserType(j)], errfatal)

				}
			}
			return instances, fmt.Errorf("%s: %w", userTypeName[UserType(i)], err)
		}
	}
	return instances, nil
}

func Init(serverconf config.ConfMappable, envVariables env.VarMappable, hviLog logger.Loggable) ([]Instanciable, error) {
	if serverconf == nil {
		return nil, fmt.Errorf("server configuration is nil")
	}
	if envVariables == nil {
		return nil, fmt.Errorf("environnement variables is nil")
	}
	if hviLog == nil {
		return nil, fmt.Errorf("hviLog is nil")
	}

	dbConfigs, err := initDBConfig(serverconf, envVariables)
	if err != nil {
		return nil, fmt.Errorf("fail to init configuration for: %w", err)
	}
	instances, err := createInstances(dbConfigs, hviLog)
	if err != nil {
		return nil, fmt.Errorf("fail to init connection for: %w", err)
	}
	return instances, nil
}

func instancesClose(instances []Instanciable) error {
	var errs []error
	for i := range MaxUserType {
		err := instances[i].CloseConnection()
		if err != nil {
			errs = append(errs, fmt.Errorf("%s : %w", userTypeName[UserType(i)], err))
		}
	}
	return errors.Join(errs...)
}

func Close(instances []Instanciable) error {
	err := instancesClose(instances)
	if err != nil {
		return fmt.Errorf("fail to close: %w", err)
	}
	return nil
}
