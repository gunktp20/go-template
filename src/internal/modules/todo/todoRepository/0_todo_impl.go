package repository

import (
	todoDto "github.com/Bluebirdsconsult/nerd-base-be/src/internal/modules/todo/todoDto"
	"gorm.io/gorm"
)

// Constructor and instance
type todoGormRepository struct {
	db *gorm.DB
}

func NewTodoGormRepository(db *gorm.DB) TodoRepositoryService {
	return &todoGormRepository{db}
}

// Implementation layer
func (r *todoGormRepository) CreateTodo(createTodoReq *todoDto.CreateTodoReq) (*todoDto.CreateTodoRes, error) {
	return &todoDto.CreateTodoRes{}, nil
}

// UpdateTodoDetailsByIDWithTx updates a todo within a transaction
func (r *todoGormRepository) UpdateTodoDetailsByID(todoID string, req *todoDto.UpdateTodoDetailsReq) error {
	return nil
}

// DeleteTodoByID deletes a todo by its ID
func (r *todoGormRepository) DeleteTodoByID(todoID string) error {
	return nil
}

// GetTodoByID fetches a todo by ID
func (r *todoGormRepository) GetTodoByID(todoID string) (*todoDto.TodoRes, error) {
	return &todoDto.TodoRes{}, nil
}

// GetAllTodo fetches all todos matching a keyword (simple title search)
func (r *todoGormRepository) GetAllTodo(keyword string) (*[]todoDto.TodoRes, int64, error) {

	return &[]todoDto.TodoRes{}, 0, nil
}
