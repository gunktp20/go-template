package repository

import (
	todoDto "github.com/Bluebirdsconsult/nerd-base-be/src/internal/modules/todo/todoDto"
)

type (
	TodoRepositoryService interface {
		CreateTodo(createTodoReq *todoDto.CreateTodoReq) (*todoDto.CreateTodoRes, error)
		GetAllTodo(keyword string) (*[]todoDto.TodoRes, int64, error)
		GetTodoByID(todoID string) (*todoDto.TodoRes, error)
		UpdateTodoDetailsByID(todoID string, updateTodoDetailsReq *todoDto.UpdateTodoDetailsReq) error
		DeleteTodoByID(todoID string) error
	}
)
