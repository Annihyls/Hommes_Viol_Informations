package services

import (
	db "hvi_server/database"
	"hvi_server/security"
)

type Auth struct {
	instances []db.Instanciable
}

func createAuthService(instances []db.Instanciable) Auth {
	return Auth{
		instances: instances,
	}
}
func (auth *Auth) Authenticate(email string, password *security.SecureString) (bool, error) {
	rows, err := auth.instances[db.EXTERNAL].QuerySQL("SELECT EXISTS (SELECT 1 FROM person WHERE email = $1 AND password = $2)", email, security.GetSecureStringContent(password))
	security.DestroySecureString(password)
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
