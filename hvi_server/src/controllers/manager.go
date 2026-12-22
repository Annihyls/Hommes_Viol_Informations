package controllers

import (
	config "hvi_server/serverconfig"
	"hvi_server/services"
	"os"
)

type Manager struct {
	homeController    Home
	authController    Auth
	accountController Account
	staticController  Static
}

func CreateControllerManager(sm services.Manager, confMap config.ConfMappable) Manager {
	tmplFS := os.DirFS(confMap.Get(config.TemplateDirPath))
	staticFS := os.DirFS(confMap.Get(config.StaticDirPath))
	layoutPath := "layout.html"
	navigationPath := "navigation.html"
	return Manager{
		homeController:    createHomeController(tmplFS, layoutPath, navigationPath),
		authController:    createAuthController(tmplFS, layoutPath, navigationPath, sm.GetAuthService()),
		accountController: createAccountController(tmplFS, layoutPath, navigationPath, sm.GetAccountService()),
		staticController:  createStaticController(staticFS),
	}
}

func (cm Manager) GetHomeController() Home {
	return cm.homeController
}
func (cm Manager) GetAuthController() Auth {
	return cm.authController
}
func (cm Manager) GetAccountController() Account {
	return cm.accountController
}
func (cm Manager) GetStaticController() Static {
	return cm.staticController
}
