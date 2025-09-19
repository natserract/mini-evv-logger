package dtos

type GetScheduleStatsResponseDTO struct {
	TotalMissedSchedules          int64 `json:"total_missed_schedules"`
	TotalUpcomingTodaySchedules   int64 `json:"total_upcoming_today_schedules"`
	TotalTodaysCompletedSchedules int64 `json:"total_todays_completed_schedules"`
}
