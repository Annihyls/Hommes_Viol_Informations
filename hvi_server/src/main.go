package main

import (
	"context"
	"hvi_server/database"
	env "hvi_server/environnement"
	"hvi_server/routes"
	config "hvi_server/serverconfig"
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
	cfc := config.NewServerConfFile()
	serverconf, cfgErr := config.Load(cfc, envVarMap)
	if cfgErr != nil {
		logger.Fatal("Fail to load configuration: %v", cfgErr)
	}
	logger.Info("hvi_server.conf loaded")

	instances, dbErr := database.Init(serverconf, envVarMap)
	if dbErr != nil {
		logger.Fatal("Fail to open instances in database: %v", dbErr)
	}
	logger.Info("Databases connections opened")
	routes.Init(serverconf)
	logger.Info("Routes created")
	srv := &http.Server{
		Addr: "[::1]:8080",
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil &&
			err != http.ErrServerClosed {
			logger.Error("%v\n", err)
			return
		}
	}()
	logger.Info("Server started at: http://[::1]:8080")

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Fatal("Fail to shutdown server: %v", err)
	}

	if err := database.Close(instances); err != nil {
		logger.Fatal("Fail to close instances in database: %v", err)
	}
	logger.Info("All database connections closed")
	logger.Info("Server stopped")
}
