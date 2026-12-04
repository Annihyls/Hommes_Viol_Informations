package controllers

import (
	config "hvi_server/serverconfig"
	"hvi_server/services"
	"path/filepath"
)

type Manager struct {
	homeController   Home
	loginController  Login
	personController Person
	staticController Static
}

func CreateControllerManager(sm services.Manager, confMap config.ConfMappable) Manager {
	tmplDirPath := confMap.Get(config.TemplateDirPath)
	layoutPath := filepath.Join(tmplDirPath, "layout.html")
	staticDirPath := confMap.Get(config.StaticDirPath)
	return Manager{
		homeController:   createHomeController(layoutPath, tmplDirPath),
		loginController:  createLoginController(layoutPath, tmplDirPath, sm.GetAuthService()),
		personController: createPersonController(tmplDirPath, sm.GetPersonService()),
		staticController: createStaticController(layoutPath, tmplDirPath, staticDirPath),
	}
}

func (cm Manager) GetHomeController() Home {
	return cm.homeController
}
func (cm Manager) GetLoginController() Login {
	return cm.loginController
}
func (cm Manager) GetPersonController() Person {
	return cm.personController
}
func (cm Manager) GetStaticController() Static {
	return cm.staticController
}
