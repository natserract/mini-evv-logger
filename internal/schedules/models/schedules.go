package models

import (
	"time"

	taskModel "github.com/natserract/mini-evv-logger/internal/tasks/models"
	userModel "github.com/natserract/mini-evv-logger/internal/users/models"
)

type ScheduleReadModel struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	OccurrenceID string    `json:"occurrence_id"`
	Status       string    `json:"status"`
	StartDate    time.Time `json:"start_date"`
	EndDate      time.Time `json:"end_date"`
	StartTime    string    `json:"start_time"`
	EndTime      string    `json:"end_time"`
	Latitude     float64   `json:"latitude"`
	Longitude    float64   `json:"longitude"`
	Address      string    `json:"address"`
	City         string    `json:"city"`
	Region       string    `json:"region"`
	State        string    `json:"state"`
	Country      string    `json:"country"`
	PostCode     string    `json:"post_code"`
	TimeZone     string    `json:"time_zone"`
	GMapIFrame   string    `json:"gmap_iframe"`
	Notes        string    `json:"notes"`

	// Associations
	User  *userModel.UserReadModel   `json:"User,omitempty"`
	Tasks []*taskModel.TaskReadModel `json:"Tasks,omitempty"`
}
