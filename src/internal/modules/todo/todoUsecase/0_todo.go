package usecase

import (
	todoDto "github.com/Bluebirdsconsult/nerd-base-be/src/internal/modules/todo/todoDto"
)

type (
	TodoUsecaseService interface {
		DeleteTodoByID(todoID string) error
		GetAllTodos(keyword string) (*[]todoDto.TodoRes, int64, error)
		GetTodoByID(todoID string) (*todoDto.TodoRes, error)
		CreateTodo(createTodoReq *todoDto.CreateTodoReq) (*todoDto.CreateTodoRes, error)
		UpdateTodoDetailsByID(todoID string, updateTodoDetailsReq *todoDto.UpdateTodoDetailsReq) error
	}
)
