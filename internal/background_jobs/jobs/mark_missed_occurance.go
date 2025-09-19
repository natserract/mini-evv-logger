package jobs

import (
	"context"
	"fmt"
	"runtime/debug"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/natserract/mini-evv-logger/pkg/database/postgres"
	"github.com/natserract/mini-evv-logger/pkg/logger"
	"github.com/natserract/mini-evv-logger/pkg/sentryutil"
	"github.com/natserract/mini-evv-logger/schema/postgres/gen"
	"github.com/sourcegraph/conc/pool"
)

var (
	numWorkers = 10  // how many workers in pool
	batchSize  = 100 // how many occurrences per worker batch
)

type MarkMissedOccuranceJob struct {
	log logger.Logger
	db  *postgres.Postgres
	dal gen.Querier
}

func NewMarkMissedOccuranceJob(
	log logger.Logger,
	db *postgres.Postgres,
	dal gen.Querier,
) *MarkMissedOccuranceJob {
	return &MarkMissedOccuranceJob{
		log: log,
		db:  db,
		dal: dal,
	}
}

func (job *MarkMissedOccuranceJob) StartScheduled() {
	if err := job.Start(); err != nil {
		job.log.Errorf("scheduler: %s (mark_missed_occurance)", err)
	}
}

func (job *MarkMissedOccuranceJob) Start() (err error) {
	ctx := context.Background()

	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("backup: %s (worker panic)\nstack: %s", r, debug.Stack())
			sentryutil.SentryErrorWithExtras(err, "background_job:mark_missed_occurance", map[string]interface{}{
				"stack": string(debug.Stack()),
				"error": err,
			})
			job.log.Error(err)
		}
	}()

	start := time.Now()
	job.log.Info("mark_missed_occurance: started...")

	p := pool.New().WithMaxGoroutines(numWorkers)
	for i := range make([]int, numWorkers) {
		offset := i * batchSize
		p.Go(func() {
			if err := job.db.WithTx(ctx, nil, func(tx pgx.Tx) error {
				ids, err := job.dal.MarkMissedOccurances(ctx, tx, gen.MarkMissedOccurancesParams{
					Limit:  int32(batchSize),
					Offset: int32(offset),
				})
				if err != nil {
					return err
				}
				job.log.Infof("mark_missed_occurance: worker %d completed with %d results", i, len(ids))

				return nil
			}); err != nil {
				job.log.Error(err)
			}
		})
	}

	elapsed := time.Since(start)
	job.log.Infof("mark_missed_occurance: completed in %s", elapsed)

	return nil
}
