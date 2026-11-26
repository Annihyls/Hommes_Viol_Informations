package services

import (
	db "hvi_server/database"
	"hvi_server/models"
	"hvi_server/security"
)

type Auth struct {
	instances db.Instances
}

func createAuthService(instances db.Instances) Auth {
	return Auth{
		instances: instances,
	}
}
func (auth *Auth) Authenticate(email string, password *security.SecureString) (*models.Person, error) {
	rows, err := auth.instances.QuerySQLAsExternal("SELECT id, name, role FROM person WHERE email = $1 AND password = $2", email, password.GetContent())
	password.Destroy()
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var person models.Person
	if rows.Next() {
		errScan := rows.Scan(&person.ID, &person.Name, &person.Role)
		if errScan != nil {
			return nil, errScan
		}
	}
	return &person, nil
}
