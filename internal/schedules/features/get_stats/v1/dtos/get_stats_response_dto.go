package dtos

type GetScheduleStatsResponseDTO struct {
	TotalMissedSchedule          int `json:"total_missed_schedule"`
	TotalUpcomingTodaySchedule   int `json:"total_upcoming_today_schedule"`
	TotalTodaysCompletedSchedule int `json:"total_todays_completed_schedule"`
}
