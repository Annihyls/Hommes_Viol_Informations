package services

import db "hvi_server/database"

type Manager struct {
	personService Person
}

func CreateServicesManager(instances []db.Instanciable) Manager {
	return Manager{
		personService: createPersonService(instances),
	}
}

func (sm Manager) GetPersonService() Person {
	return sm.personService
}
