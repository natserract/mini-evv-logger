package commands

import validation "github.com/go-ozzo/ozzo-validation"

type EndVisit struct {
	ScheduleID string
}

func NewEndVisit(command *EndVisit) (*EndVisit, error) {
	err := command.Validate()
	if err != nil {
		return nil, err
	}

	return command, nil
}

func (dto *EndVisit) Validate() error {
	return validation.ValidateStruct(dto,
		validation.Field(&dto.ScheduleID, validation.Required),
	)
}
