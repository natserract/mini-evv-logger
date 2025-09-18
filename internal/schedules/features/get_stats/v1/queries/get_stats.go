package queries

type GetScheduleStats struct{}

func NewGetScheduleStats(query *GetScheduleStats) (*GetScheduleStats, error) {
	if err := query.Validate(); err != nil {
		return nil, err
	}

	return query, nil
}

func (dto *GetScheduleStats) Validate() error {
	return nil
}
