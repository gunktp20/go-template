package server

import (
	todoHandler "github.com/Bluebirdsconsult/nerd-base-be/src/internal/modules/todo/todoHandler"
	todoRouter "github.com/Bluebirdsconsult/nerd-base-be/src/internal/modules/todo/todoRouter"
	todoUsecase "github.com/Bluebirdsconsult/nerd-base-be/src/internal/modules/todo/todoUsecase"
	"github.com/Bluebirdsconsult/nerd-base-be/src/pkg/config"
	"github.com/Bluebirdsconsult/nerd-base-be/src/pkg/middleware"
	"github.com/gofiber/fiber/v2"
)

func (s *fiberServer) SetupTodo(api fiber.Router, conf *config.Config) {

	todoUsecase := todoUsecase.NewTodoUsecase(s.container.Repositories.TodoRepo)
	todoHttpHandler := todoHandler.NewTodoHttpHandler(todoUsecase)

	// Routers
	todoRouter.SetTodoRoutes(api, todoHttpHandler, middleware.Ident, middleware.PermissionCheck)
}
