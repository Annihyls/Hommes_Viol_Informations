package services

import (
	db "hvi_server/database"
	"hvi_server/models"
	"uuid"
)

type Person struct {
	instances []db.Instanciable
}

func createPersonService(instances []db.Instanciable) Person {
	return Person{
		instances: instances,
	}
}

func (us *Person) GetPersonByID(id uuid.UUID) (models.Person, error) {
	return models.Person{
		Name:  "toto",
		Email: "titi@toto.fr",
		UUID:  id,
	}, nil
}
