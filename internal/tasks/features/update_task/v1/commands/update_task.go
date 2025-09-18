package commands

import validation "github.com/go-ozzo/ozzo-validation"

type UpdateTask struct {
	ID string
}

func NewUpdateTask(command *UpdateTask) (*UpdateTask, error) {
	err := command.Validate()
	if err != nil {
		return nil, err
	}

	return command, nil
}

func (dto *UpdateTask) Validate() error {
	return validation.ValidateStruct(dto,
		validation.Field(&dto.ID, validation.Required),
	)
}
