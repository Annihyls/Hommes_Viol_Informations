package services

import (
	db "hvi_server/database"
	"hvi_server/models"
	"hvi_server/security"
	"time"
	"uuid"
)

type Account interface {
	GetAccountByID(id uuid.UUID) (*models.Account, error)
	CreateAccount(*models.Account, *security.SecureString) error
}

type accountService struct {
	instances     db.Instances
	hashGenerator security.HashGenerable
}

func createAccountService(instances db.Instances, hashGenerator security.HashGenerable) accountService {
	return accountService{
		instances:     instances,
		hashGenerator: hashGenerator,
	}
}

func (ps accountService) GetAccountByID(id uuid.UUID) (*models.Account, error) {
	rows, err := ps.instances.QuerySQLAsExternal("SELECT id, username, email FROM account WHERE id = $1", id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	if !rows.Next() {
		return nil, &ErrDatasNotFound{
			field: "account inexistant",
		}
	}
	var account models.Account
	errScan := rows.Scan(&account.ID, &account.Username, &account.Email)
	if errScan != nil {
		return nil, errScan
	}
	return &account, nil
}

func (as accountService) CreateAccount(account *models.Account, password *security.SecureString) error {
	hashedPassword := as.hashGenerator.HashPassword(password)
	_, err := as.instances.QuerySQLAsInternal("INSERT INTO account (id, username, email, hashed_password, is_email_verified, date_account_creation, date_last_connection, role) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)", account.ID, account.Username, account.Email, hashedPassword, false, time.Now(), time.Now(), account.Role)
	if err != nil {
		return err
	}
	return nil
}
