package controllers

import (
	config "hvi_server/serverconfig"
	"hvi_server/services"
	"os"
	"path/filepath"
)

type Manager struct {
	homeController   Home
	authController   Auth
	personController Person
	staticController Static
}

func CreateControllerManager(sm services.Manager, confMap config.ConfMappable) Manager {
	tmplDirPath := confMap.Get(config.TemplateDirPath)
	layoutPath := filepath.Join(tmplDirPath, "layout.html")
	staticDirPath := confMap.Get(config.StaticDirPath)
	tmplFS := os.DirFS(tmplDirPath)
	return Manager{
		homeController:   createHomeController(layoutPath, tmplDirPath),
		authController:   createAuthController(layoutPath, tmplDirPath, sm.GetAuthService()),
		personController: createPersonController(tmplFS, sm.GetPersonService()),
		staticController: createStaticController(staticDirPath),
	}
}

func (cm Manager) GetHomeController() Home {
	return cm.homeController
}
func (cm Manager) GetAuthController() Auth {
	return cm.authController
}
func (cm Manager) GetPersonController() Person {
	return cm.personController
}
func (cm Manager) GetStaticController() Static {
	return cm.staticController
}
