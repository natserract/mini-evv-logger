package dtos

type GetSchedulesQueryDTO struct {
	Today string `form:"filter[today]"`
}
