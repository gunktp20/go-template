package server

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/Bluebirdsconsult/nerd-base-be/src/pkg/config"
	gormPgDatabase "github.com/Bluebirdsconsult/nerd-base-be/src/pkg/database/gormPostgres"
	"github.com/Bluebirdsconsult/nerd-base-be/src/pkg/di"
	"github.com/Bluebirdsconsult/nerd-base-be/src/pkg/utils"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/swagger"
)

type (
	Server interface {
		Start()
		Shutdown(ctx context.Context) error
	}

	fiberServer struct {
		app       *fiber.App
		db        gormPgDatabase.Database
		conf      *config.Config
		container *di.Container
	}
)

func NewFiberServer(conf *config.Config, db gormPgDatabase.Database) Server {

	fiberApp := fiber.New(fiber.Config{
		ReadBufferSize:        60 * 1024,
		BodyLimit:             20 * 1024 * 1024, // 20MB
		DisableStartupMessage: false,
	})

	container := di.NewContainer(conf, db)

	server := &fiberServer{
		app:       fiberApp,
		db:        db,
		conf:      conf,
		container: container,
	}

	return server
}

func (s *fiberServer) Start() {

	if s.conf.Logger.Enabled {
		s.app.Use(logger.New())
	}

	s.app.Use(cors.New(cors.Config{
		AllowOrigins:     s.conf.CORS.AllowOrigins,
		AllowMethods:     s.conf.CORS.AllowMethods,
		AllowHeaders:     s.conf.CORS.AllowHeaders,
		AllowCredentials: s.conf.CORS.AllowCredentials,
	}))
	s.app.Use(recover.New(recover.Config{EnableStackTrace: true}))

	// ? Default health check endpoint
	s.app.Get("", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "Good health",
		})
	})

	s.app.Get("/healthz", func(c *fiber.Ctx) error {

		version := os.Getenv("VERSION")
		return c.JSON(fiber.Map{
			"version": version,
		})
	})

	api := s.app.Group("/v1")
	// ? Initialize routes (include Swagger)
	s.InitializeModules(api)

	port := utils.GetEnv("PORT", "8080")
	if err := s.app.Listen(fmt.Sprintf(":%v", port)); err != nil {
		panic(fmt.Sprintf("Failed to start server: %v", err))
	}
}

func (s *fiberServer) InitializeModules(api fiber.Router) {

	if s.conf.Swagger.Enabled {
		s.app.Get("/swagger/*", swagger.HandlerDefault)
		log.Println("Swagger is enabled and available at /swagger/index.html")
	}

	// ? Ident middleware on top of http layer
	// s.app.Use(ident)

	// ? initial http handler layer
	s.SetupTodo(api, s.conf)
}

func (s *fiberServer) Shutdown(ctx context.Context) error {
	log.Println("Shutting down Fiber app...")
	if err := s.app.Shutdown(); err != nil {
		log.Printf("Error shutting down Fiber: %v", err)
		return err
	}

	// ? Cron Job Stopping
	log.Println("Stopping cron jobs...")

	log.Println("Closing database connection...")
	if err := s.db.Close(); err != nil {
		log.Printf("Error closing database: %v", err)
	}

	log.Println("Server shutdown complete.")
	return nil
}
