package handler

import (
	todoUsecase "github.com/Bluebirdsconsult/nerd-base-be/src/internal/modules/todo/todoUsecase"
	"github.com/gofiber/fiber/v2"
)

// Constructor and instance

type todoHttpHandler struct {
	todoUsecase todoUsecase.TodoUsecaseService
}

func NewTodoHttpHandler(usecase todoUsecase.TodoUsecaseService) TodoHttpHandlerService {
	return &todoHttpHandler{todoUsecase: usecase}
}

// Implementation layer

func (h *todoHttpHandler) CreateTodo(c *fiber.Ctx) error {
	return nil
}
func (h *todoHttpHandler) GetAllTodos(c *fiber.Ctx) error {
	return nil
}
func (h *todoHttpHandler) UpdateTodoDetailsByID(c *fiber.Ctx) error {
	return nil
}
func (h *todoHttpHandler) DeleteTodoByID(c *fiber.Ctx) error {
	return nil
}
func (h *todoHttpHandler) GetTodoByID(c *fiber.Ctx) error {
	return nil
}
func (h *todoHttpHandler) UpdateTodoOrder(c *fiber.Ctx) error {
	return nil
}
