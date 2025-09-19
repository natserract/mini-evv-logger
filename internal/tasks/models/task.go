package models

type TaskReadModel struct {
	Name        string `json:"name"`
	Status      string `json:"status"`
	Description string `json:"description"`
}
