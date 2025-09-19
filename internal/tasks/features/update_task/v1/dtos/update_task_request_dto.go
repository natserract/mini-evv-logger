package dtos

type UpdateTaskRequestDTO struct {
	Event string  `json:"event" binding:"required"`
	Notes *string `json:"notes,omitempty"`
}
