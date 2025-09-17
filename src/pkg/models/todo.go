package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Todo struct {
	ID          string `gorm:"type:uuid;primaryKey;not null" json:"id"`
	Description string `gorm:"not null" json:"description"`
	AssigneeID  string `gorm:"not null" json:"assignee_id"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

func (todo *Todo) BeforeCreate(tx *gorm.DB) (err error) {
	if todo.ID == "" {
		todo.ID = uuid.New().String()
	}

	return
}
