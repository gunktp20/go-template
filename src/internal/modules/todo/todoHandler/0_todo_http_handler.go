package handler

import (
	"github.com/gofiber/fiber/v2"
)

type (
	TodoHttpHandlerService interface {
		CreateTodo(c *fiber.Ctx) error
		GetAllTodos(c *fiber.Ctx) error
		UpdateTodoDetailsByID(c *fiber.Ctx) error
		DeleteTodoByID(c *fiber.Ctx) error
		GetTodoByID(c *fiber.Ctx) error
		UpdateTodoOrder(c *fiber.Ctx) error
	}
)
