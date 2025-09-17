package usecase

import (
	todoDto "github.com/Bluebirdsconsult/nerd-base-be/src/internal/modules/todo/todoDto"
	todoRepository "github.com/Bluebirdsconsult/nerd-base-be/src/internal/modules/todo/todoRepository"
)

type todoUsecase struct {
	todoRepo todoRepository.TodoRepositoryService
}

func NewTodoUsecase(todoRepo todoRepository.TodoRepositoryService) TodoUsecaseService {
	return &todoUsecase{
		todoRepo: todoRepo,
	}
}

func (u *todoUsecase) CreateTodo(createTodoReq *todoDto.CreateTodoReq) (*todoDto.CreateTodoRes, error) {
	return &todoDto.CreateTodoRes{}, nil
}

func (u *todoUsecase) GetAllTodos(keyword string) (*[]todoDto.TodoRes, int64, error) {
	return &[]todoDto.TodoRes{}, 0, nil
}

func (u *todoUsecase) GetTodoByID(todoID string) (*todoDto.TodoRes, error) {
	return &todoDto.TodoRes{}, nil
}

func (u *todoUsecase) UpdateTodoDetailsByID(todoID string, updateTodoDetailsReq *todoDto.UpdateTodoDetailsReq) error {
	return nil
}

func (u *todoUsecase) DeleteTodoByID(todoID string) error {
	return nil
}
