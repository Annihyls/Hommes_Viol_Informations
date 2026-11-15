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
	hvi_log := logger.NewHVILogger()
	hvi_log.Info("Server starting boot...")
	envVarMap, envErr := env.CreateVarMap()
	if envErr != nil {
		hvi_log.Fatal("Fail to retrieve environment variables: %v", envErr)
	}
	hvi_log.Info("environnement variables retrieved")
	cfc := config.NewServerConfFile()
	serverconf, cfgErr := config.Load(cfc, envVarMap, hvi_log)
	if cfgErr != nil {
		hvi_log.Fatal("Fail to load configuration: %v", cfgErr)
	}
	hvi_log.Info("hvi_server.conf loaded")

	instances, dbErr := database.Init(serverconf, envVarMap, hvi_log)
	if dbErr != nil {
		hvi_log.Fatal("Fail to open instances in database: %v", dbErr)
	}
	hvi_log.Info("Databases connections opened")
	routes.Init(serverconf)
	hvi_log.Info("Routes created")
	srv := &http.Server{
		Addr: "[::1]:8080",
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil &&
			err != http.ErrServerClosed {
			hvi_log.Error("%v\n", err)
			return
		}
	}()
	hvi_log.Info("Server started at: http://[::1]:8080")

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		hvi_log.Fatal("Fail to shutdown server: %v", err)
	}

	if err := database.Close(instances); err != nil {
		hvi_log.Fatal("Fail to close instances in database: %v", err)
	}
	hvi_log.Info("All database connections closed")
	hvi_log.Info("Server stopped")
}
