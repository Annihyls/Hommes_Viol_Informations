package main

import (
	"context"
	"hvi_server/controllers"
	db "hvi_server/database"
	env "hvi_server/environnement"
	hvi_router "hvi_server/router"
	"hvi_server/security"
	config "hvi_server/serverconfig"
	"hvi_server/services"
	"hvi_server/utils/logger"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	logger.Info("Server starting boot...")
	envVarMap, envErr := env.CreateVarMap()
	if envErr != nil {
		logger.Fatal("Fail to retrieve environment variables: %v", envErr)
	}
	logger.Info("environnement variables retrieved")
	cfr := config.NewConfFileReader()
	confmap, cfgErr := config.Load(cfr, envVarMap)
	if cfgErr != nil {
		logger.Fatal("Fail to load configuration: %v", cfgErr)
	}
	logger.Info("hvi_server.conf loaded")

	instances, dbErr := db.CreateInstances(
		confmap,
		envVarMap,
		func(config db.DBConfig) db.Instanciable {
			return db.NewDBInstance(config)
		},
	)
	if dbErr != nil {
		logger.Fatal("Fail to open instances in database: %v", dbErr)
	}
	logger.Info("Databases connections opened")
	hashGeneratorPasswords := security.CreateSHA512Generator(envVarMap.SecureGet(env.SecreteKeyPasswords))
	hashGeneratorTokens := security.CreateSHA512Generator(envVarMap.SecureGet(env.SecreteKeyTokens))
	logger.Info("Hash Generators created")
	serviceManager := services.CreateServicesManager(instances, hashGeneratorPasswords)
	logger.Info("Services created")
	controllerManager := controllers.CreateControllerManager(serviceManager, confmap)
	logger.Info("Controllers created")
	tokenGenerator := security.CreateTokenGenerator(hashGeneratorTokens)
	logger.Info("Token generator created")
	hviRouter := hvi_router.CreateHVIRouter(controllerManager, tokenGenerator)
	logger.Info("Routes created")
	servAddr := confmap.Get(config.ServerHost) + ":" + confmap.Get(config.ServerPort)
	srv := &http.Server{
		Addr:    servAddr,
		Handler: hviRouter,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil &&
			err != http.ErrServerClosed {
			logger.Error("%v\n", err)
			return
		}
	}()
	logger.Info("Server started at: http://%s", servAddr)

	sig := make(chan os.Signal, 2)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	<-sig

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Fatal("Fail to shutdown server: %v", err)
	}

	if err := instances.Close(); err != nil {
		logger.Fatal("Fail to close instances in database: %v", err)
	}
	logger.Info("All database connections closed")
	logger.Info("Server stopped")
}
