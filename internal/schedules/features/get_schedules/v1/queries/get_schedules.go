package queries

import "github.com/natserract/mini-evv-logger/internal/schedules/features/get_schedules/v1/dtos"

type GetSchedules struct {
	Filter *dtos.GetSchedulesQueryDTO
}

func NewGetSchedules(query *GetSchedules) (*GetSchedules, error) {
	if err := query.Validate(); err != nil {
		return nil, err
	}

	return query, nil
}

func (dto *GetSchedules) Validate() error {
	return nil
}
