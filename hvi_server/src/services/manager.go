package services

import (
	db "hvi_server/database"
	"hvi_server/security"
)

type Manager struct {
	authService    Auth
	accountService Account
}

func CreateServicesManager(instances db.Instances, hashGenerator security.HashGenerable) Manager {
	return Manager{
		authService:    createAuthService(instances, hashGenerator),
		accountService: createAccountService(instances, hashGenerator),
	}
}

func (sm Manager) GetAuthService() Auth {
	return sm.authService
}

func (sm Manager) GetAccountService() Account {
	return sm.accountService
}
