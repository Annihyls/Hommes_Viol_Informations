package controllers

import (
	config "hvi_server/serverconfig"
	"hvi_server/services"
	"io/fs"
	"os"
)

type FSPathable interface {
	getPaths() (fs.FS, []string)
}

type Manager struct {
	homeController   Home
	authController   Auth
	personController Person
	staticController Static
}

func CreateControllerManager(sm services.Manager, confMap config.ConfMappable) Manager {
	tmplFS := os.DirFS(confMap.Get(config.TemplateDirPath))
	staticFS := os.DirFS(confMap.Get(config.StaticDirPath))
	layoutPath := "layout.html"
	headerPath := "header.html"
	return Manager{
		homeController:   createHomeController(tmplFS, layoutPath, headerPath),
		authController:   createAuthController(tmplFS, layoutPath, headerPath, sm.GetAuthService()),
		personController: createPersonController(tmplFS, sm.GetPersonService()),
		staticController: createStaticController(staticFS),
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
