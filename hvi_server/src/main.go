package main

import (
	"context"
	"hvi_server/controllers"
	db "hvi_server/database"
	env "hvi_server/environnement"
	"hvi_server/middleware"
	hvi_router "hvi_server/router"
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
	hviLog := logger.CreateHVILogger()
	hviLog.Info("Server starting boot...")
	envVarMap, envErr := env.CreateVarMap()
	if envErr != nil {
		hviLog.Fatal("Fail to retrieve environment variables: %v", envErr)
	}
	hviLog.Info("environnement variables retrieved")
	cfr := config.NewConfFileReader()
	confmap, cfgErr := config.Load(cfr, envVarMap, hviLog)
	if cfgErr != nil {
		hviLog.Fatal("Fail to load configuration: %v", cfgErr)
	}
	hviLog.Info("hvi_server.conf loaded")

	instances, dbErr := db.CreateInstances(
		confmap,
		envVarMap,
		func(config db.DBConfig) db.Instanciable {
			return db.NewDBInstance(config)
		},
	)
	if dbErr != nil {
		hviLog.Fatal("Fail to open instances in database: %v", dbErr)
	}
	hviLog.Info("Databases connections opened")
	hviRouter := hvi_router.CreateHVIRouter()
	serviceManager := services.CreateServicesManager(instances)
	controllerManager := controllers.CreateControllerManager(serviceManager, confmap)
	hvi_router.Init(hviRouter, controllerManager)
	hviLog.Info("Routes created")
	servAddr := confmap.Get(config.ServerHost) + ":" + confmap.Get(config.ServerPort)
	srv := &http.Server{
		Addr:    servAddr,
		Handler: middleware.MethodOverride(hviRouter),
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil &&
			err != http.ErrServerClosed {
			hviLog.Error("%v\n", err)
			return
		}
	}()
	hviLog.Info("Server started at: http://%s", servAddr)

	sig := make(chan os.Signal, 2)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	<-sig

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		hviLog.Fatal("Fail to shutdown server: %v", err)
	}

	if err := instances.Close(); err != nil {
		hviLog.Fatal("Fail to close instances in database: %v", err)
	}
	hviLog.Info("All database connections closed")
	hviLog.Info("Server stopped")
}
