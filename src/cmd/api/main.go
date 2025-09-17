// @title Digital HubX API
// @description Digital HubX API.
// @version 1.0.0
// @contact.name API Support (Tannapong)
// @contact.url mailto:zTanapongR@pttep.com
// @contact.email zTanapongR@pttep.com

// @securityDefinitions.apiKey	BearerAuth
// @in							header
// @name						Authorization
// @description		This security definition is used for authenticating API requests using a Bearer token. Clients must include the token in the Authorization header formatted as "Bearer {token}".
package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Bluebirdsconsult/nerd-base-be/src/pkg/config"
	"github.com/Bluebirdsconsult/nerd-base-be/src/pkg/database/gormPostgres"
	"github.com/Bluebirdsconsult/nerd-base-be/src/server"
)

func main() {
	configPath := "./configuration"
	ctx := context.Background()

	conf, err := config.GetConfig(configPath)
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	db := gormPostgres.NewGormPostgresDatabase(ctx, conf)
	srv := server.NewFiberServer(conf, db)

	// Create a channel to listen for system signals
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	// Run the server in a separate goroutine
	go func() {
		srv.Start()
	}()

	log.Println("Server is running... Press Ctrl+C to shut down.")

	// Wait for termination signal
	<-quit

	log.Println("Gracefully shutting down...")

	// Shut down the server with a timeout context
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server shutdown failed: %v", err)
	}

	log.Println("Server has been stopped successfully.")
}
