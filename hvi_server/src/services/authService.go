package services

import (
	db "hvi_server/database"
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
func (auth *Auth) Authenticate(email string, password *security.SecureString) (bool, error) {
	rows, err := auth.instances.QuerySQLAsExternal("SELECT EXISTS (SELECT 1 FROM person WHERE email = $1 AND password = $2)", email, password.GetContent())
	password.Destroy()
	if err != nil {
		return false, err
	}
	defer rows.Close()
	var exists bool
	if rows.Next() {
		errScan := rows.Scan(&exists)
		if errScan != nil {
			return false, errScan
		}
	}
	return exists, nil
}
