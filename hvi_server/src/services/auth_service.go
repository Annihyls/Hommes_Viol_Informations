package services

import (
	db "hvi_server/database"
	"hvi_server/models"
	"hvi_server/security"
)

type Auth interface {
	Authenticate(email string, password *security.SecureString) (*models.Account, error)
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
func (auth authService) Authenticate(email string, password *security.SecureString) (*models.Account, error) {
	hashedPassword := auth.hashGenerator.HashPassword(password)
	password.Destroy()
	rows, err := auth.instances.QuerySQLAsExternal("SELECT id, username, email, is_email_verified, date_account_creation, date_last_connection, role FROM account WHERE email = $1 AND hashed_password = $2", email, hashedPassword)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	if !rows.Next() {
		return nil, &ErrDatasNotFound{
			field: "tuple email and password",
		}
	}

	var account models.Account
	errScan := rows.Scan(
		&account.ID,
		&account.Username,
		&account.Email,
		&account.IsEmailVerified,
		&account.DateCreation,
		&account.DateLastConnection,
		&account.Role)
	if errScan != nil {
		return nil, errScan
	}
	return &account, nil
}
