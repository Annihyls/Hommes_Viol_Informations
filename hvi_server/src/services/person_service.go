package services

import (
	db "hvi_server/database"
	"hvi_server/models"
	"uuid"
)

type Person interface {
	GetPersonByID(id uuid.UUID) (*models.Person, error)
}

type personService struct {
	instances db.Instances
}

func createPersonService(instances db.Instances) personService {
	return personService{
		instances: instances,
	}
}

func (ps personService) GetPersonByID(id uuid.UUID) (*models.Person, error) {
	rows, err := ps.instances.QuerySQLAsExternal("SELECT id, name, email FROM person WHERE id = $1", id)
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
