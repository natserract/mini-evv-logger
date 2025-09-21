package queries

import validation "github.com/go-ozzo/ozzo-validation"

type GetSchedule struct {
	ID           string
	OccurrenceID string
}

func NewGetSchedule(query *GetSchedule) (*GetSchedule, error) {
	if err := query.Validate(); err != nil {
		return nil, err
	}

	return query, nil
}

func (dto *GetSchedule) Validate() error {
	return validation.ValidateStruct(dto,
		validation.Field(&dto.ID, validation.Required),
		validation.Field(&dto.OccurrenceID, validation.Required),
	)
}
