package services

import (
	db "hvi_server/database"
	"hvi_server/security"
)

type Manager struct {
	authService   Auth
	personService Person
}

func CreateServicesManager(instances db.Instances, hashGenerator security.HashGenerable) Manager {
	return Manager{
		authService:   createAuthService(instances, hashGenerator),
		personService: createPersonService(instances, hashGenerator),
	}
}

func (sm Manager) GetAuthService() Auth {
	return sm.authService
}

func (sm Manager) GetPersonService() Person {
	return sm.personService
}
