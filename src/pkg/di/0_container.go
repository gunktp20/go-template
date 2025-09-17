package di

import (
	todoRepo "github.com/Bluebirdsconsult/nerd-base-be/src/internal/modules/todo/todoRepository"
	"github.com/Bluebirdsconsult/nerd-base-be/src/pkg/config"
	gormPostgres "github.com/Bluebirdsconsult/nerd-base-be/src/pkg/database/gormPostgres"
)

type Repositories struct {
	TodoRepo todoRepo.TodoRepositoryService
}

type Container struct {
	Repositories Repositories
}

func NewContainer(conf *config.Config, db gormPostgres.Database) *Container {
	return &Container{
		Repositories: Repositories{
			TodoRepo: todoRepo.NewTodoGormRepository(db.GetDb()),
		},
	}
}
