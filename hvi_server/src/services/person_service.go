package services

import (
	db "hvi_server/database"
	"hvi_server/models"
	"hvi_server/security"
	"time"
	"uuid"
)

type Person interface {
	GetPersonByID(id uuid.UUID) (*models.Person, error)
	CreatePerson(*models.Person, *security.SecureString) error
}

type personService struct {
	instances     db.Instances
	hashGenerator security.HashGenerable
}

func createPersonService(instances db.Instances, hashGenerator security.HashGenerable) personService {
	return personService{
		instances:     instances,
		hashGenerator: hashGenerator,
	}
}

func (ps personService) GetPersonByID(id uuid.UUID) (*models.Person, error) {
	rows, err := ps.instances.QuerySQLAsExternal("SELECT id, username, email FROM account WHERE id = $1", id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	if !rows.Next() {
		return nil, &ErrDatasNotFound{
			field: "user inexistant",
		}
	}
	var personModel models.Person
	errScan := rows.Scan(&personModel.ID, &personModel.Name, &personModel.Email)
	if errScan != nil {
		return nil, errScan
	}
	return &personModel, nil
}

func (ps personService) CreatePerson(person *models.Person, password *security.SecureString) error {
	hashedPassword := ps.hashGenerator.HashPassword(password)
	_, err := ps.instances.QuerySQLAsInternal("INSERT INTO account (id, username, email, hashed_password, is_email_verified, date_account_creation, date_last_connexion, role) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)", person.ID, person.Name, person.Email, hashedPassword, false, time.Now(), time.Now(), person.Role)
	if err != nil {
		return err
	}
	return nil
}
