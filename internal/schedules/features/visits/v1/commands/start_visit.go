package commands

import (
	"time"

	validation "github.com/go-ozzo/ozzo-validation"
)

type StartVisit struct {
	ScheduleID   string
	OccurrenceID string

	// Timestamp
	CheckInTime time.Time

	// Location
	Latitude   float64
	Longitude  float64
	Address    string
	City       string
	Region     string
	State      string
	Country    string
	PostCode   string
	TimeZone   string
	GMapIFrame string
}

func NewStartVisit(command *StartVisit) (*StartVisit, error) {
	err := command.Validate()
	if err != nil {
		return nil, err
	}

	return command, nil
}

func (dto *StartVisit) Validate() error {
	return validation.ValidateStruct(dto,
		validation.Field(&dto.ScheduleID, validation.Required),
		validation.Field(&dto.OccurrenceID, validation.Required),
		validation.Field(&dto.CheckInTime, validation.Required),
		validation.Field(&dto.Latitude, validation.Required),
		validation.Field(&dto.Longitude, validation.Required),
		validation.Field(&dto.Address, validation.Required),
	)
}
