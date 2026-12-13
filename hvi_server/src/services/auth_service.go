package services

import (
	"database/sql"
	"errors"
	db "hvi_server/database"
	"hvi_server/models"
	"hvi_server/security"
)

type Auth interface {
	Authenticate(email string, password *security.SecureString) (*models.Person, error)
}

type authService struct {
	instances db.Instances
}

func createAuthService(instances db.Instances) authService {
	return authService{
		instances: instances,
	}
}
func (auth authService) Authenticate(email string, password *security.SecureString) (*models.Person, error) {
	rows, err := auth.instances.QuerySQLAsExternal("SELECT id, name, role FROM person WHERE email = $1 AND password = $2", email, password.GetContent())
	password.Destroy()
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	if !rows.Next() {
		errRows := rows.Err()
		if errors.Is(errRows, sql.ErrNoRows) {
			return nil, &ErrDatasNotFound{
				field: "tuple email and password",
			}
		}
		return nil, errRows
	}

	var person models.Person
	errScan := rows.Scan(&person.ID, &person.Name, &person.Role)
	if errScan != nil {
		return nil, errScan
	}
	return &person, nil
}
