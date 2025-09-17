package router

import (
	todoHandler "github.com/Bluebirdsconsult/nerd-base-be/src/internal/modules/todo/todoHandler"
	"github.com/gofiber/fiber/v2"
)

func SetTodoRoutes(api fiber.Router, todoHttpHandler todoHandler.TodoHttpHandlerService, ident func(*fiber.Ctx) error, permissionCheck func(*fiber.Ctx) error) {
	todoImageRoute := api.Group("/todo")

	todoImageRoute.Get("/", ident, todoHttpHandler.GetAllTodos)
	todoImageRoute.Get("/:todo_id", ident, todoHttpHandler.GetTodoByID)

	// ? Admin RoutesS
	adminRoute := api.Group("/admin/todo", ident, permissionCheck)
	adminRoute.Post("/", todoHttpHandler.CreateTodo)
	adminRoute.Delete("/:todo_id", todoHttpHandler.DeleteTodoByID)
	adminRoute.Put("/:todo_id/details", todoHttpHandler.UpdateTodoDetailsByID)

	adminRoute.Put("/order", todoHttpHandler.UpdateTodoOrder)

}
