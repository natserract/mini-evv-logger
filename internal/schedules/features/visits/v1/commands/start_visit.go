package commands

import validation "github.com/go-ozzo/ozzo-validation"

type StartVisit struct {
	ScheduleID string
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
	)
}
