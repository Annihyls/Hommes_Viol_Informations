package services

import db "hvi_server/database"

type Manager struct {
	authService   Auth
	personService Person
}

func CreateServicesManager(instances []db.Instanciable) Manager {
	return Manager{
		authService:   createAuthService(instances),
		personService: createPersonService(instances),
	}
}

func (sm Manager) GetAuthService() Auth {
	return sm.authService
}

func (sm Manager) GetPersonService() Person {
	return sm.personService
}
