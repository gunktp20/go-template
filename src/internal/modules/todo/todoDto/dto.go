package dto

import "time"

type (
	CreateTodoReq struct {
		Description string `json:"description" validate:"required"`
		AssigneeID  string `json:"assignee_id" validate:"required"`
	}

	CreateTodoRes struct {
		ID          string `json:"id"`
		Description string `json:"description"`
		AssigneeID  string `json:"assignee_id"`
	}

	TodoRes struct {
		ID          string    `json:"id"`
		Description string    `json:"description"`
		AssigneeID  string    `json:"assignee_id"`
		CreatedAt   time.Time `json:"created_at"`
		UpdatedAt   time.Time `json:"updated_at"`
	}

	UpdateTodoDetailsReq struct {
		ID          string    `json:"id"`
		Description string    `json:"description"`
		AssigneeID  string    `json:"assignee_id"`
		CreatedAt   time.Time `json:"created_at"`
		UpdatedAt   time.Time `json:"updated_at"`
	}
)
