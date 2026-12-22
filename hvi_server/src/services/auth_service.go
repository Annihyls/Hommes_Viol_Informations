package services

import (
	db "hvi_server/database"
	"hvi_server/models"
	"hvi_server/security"
)

type Auth interface {
	Authenticate(email string, password *security.SecureString) (*models.Person, error)
}

type authService struct {
	instances     db.Instances
	hashGenerator security.HashGenerable
}

func createAuthService(instances db.Instances, hashGenerator security.HashGenerable) authService {
	return authService{
		instances:     instances,
		hashGenerator: hashGenerator,
	}
}
func (auth authService) Authenticate(email string, password *security.SecureString) (*models.Person, error) {
	hashedPassword := auth.hashGenerator.HashPassword(password)
	password.Destroy()
	rows, err := auth.instances.QuerySQLAsExternal("SELECT id, username, role FROM account WHERE email = $1 AND hashed_password = $2", email, hashedPassword)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	if !rows.Next() {
		return nil, &ErrDatasNotFound{
			field: "tuple email and password",
		}
	}

	var person models.Person
	errScan := rows.Scan(&person.ID, &person.Name, &person.Role)
	if errScan != nil {
		return nil, errScan
	}
	return &person, nil
}
