package services

import (
	db "hvi_server/database"
	"hvi_server/models"
	"uuid"
)

type Person struct {
	instances db.Instances
}

func createPersonService(instances db.Instances) Person {
	return Person{
		instances: instances,
	}
}

func (ps *Person) GetPersonByID(id uuid.UUID) (models.Person, error) {
	rows, err := ps.instances.QuerySQLAsExternal("SELECT id, name, email FROM person WHERE id = $1", id)
	var personModel models.Person
	if err != nil {
		return personModel, err
	}
	defer rows.Close()
	if rows.Next() {
		errScan := rows.Scan(&personModel.ID, &personModel.Name, &personModel.Email)
		if errScan != nil {
			return personModel, errScan
		}
	}
	return personModel, nil
}
