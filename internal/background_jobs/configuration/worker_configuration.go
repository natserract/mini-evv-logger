package configuration

import (
	"time"

	"github.com/go-co-op/gocron/v2"
	"github.com/natserract/mini-evv-logger/internal/background_jobs/common/utils"
	"github.com/natserract/mini-evv-logger/internal/background_jobs/jobs"
	"github.com/natserract/mini-evv-logger/pkg/database/postgres"
	"github.com/natserract/mini-evv-logger/pkg/logger"
	"github.com/natserract/mini-evv-logger/schema/postgres/gen"
)

var (
	DefaultTimeZone = "Asia/Makassar"
	stop            = make(chan bool, 1)
)

func Start(
	log logger.Logger,
	db *postgres.Postgres,
	dal gen.Querier,
) {
	if scheduler, err := gocron.NewScheduler(gocron.WithLocation(GetDefaultTimezone(DefaultTimeZone))); err != nil {
		log.Errorf("scheduler: %s (start)", err)
		return
	} else if scheduler != nil {
		Scheduler = scheduler

		// Mark missed occurance job
		markMissedOccurangeJobDuration := utils.Schedule("*/5 * * * *", log) // every 5 minute
		if err = NewJob("mark_missed_occurance", markMissedOccurangeJobDuration, jobs.NewMarkMissedOccuranceJob(log, db, dal).StartScheduled); err != nil {
			log.Errorf("scheduler: %s (mark_missed_occurance)", err)
		}

		// Start the scheduler.
		Scheduler.Start()
	}
}

// Shutdown stops the background workers and scheduled tasks.
func Shutdown(log logger.Logger) {
	log.Info("shutting down workers")

	stop <- true

	if Scheduler != nil {
		if err := Scheduler.Shutdown(); err != nil {
			log.Warnf("scheduler: %s (shutdown)", err)
		}
	}
}

// GetDefaultTimezone returns the default time zone, e.g. for scheduling backups
func GetDefaultTimezone(timezone string) *time.Location {
	if timezone == "" {
		return time.UTC
	}

	// Returns time zone if a valid identifier name was provided and UTC otherwise.
	if timeZone, err := time.LoadLocation(timezone); err != nil {
		return time.UTC
	} else {
		return timeZone
	}
}
