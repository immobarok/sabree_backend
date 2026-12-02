package jobs

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"sabree/internal/modules/sabreai"
)

type ScheduledCutoffArgs struct{}

func (ScheduledCutoffArgs) Kind() string {
	return "scheduled_cutoff"
}

type ScheduledCutoffWorker struct {
	river.WorkerDefaults[ScheduledCutoffArgs]
	db  *pgxpool.Pool
	ai  *sabreai.Service
	log *slog.Logger
}

func NewScheduledCutoffWorker(db *pgxpool.Pool, aiSvc *sabreai.Service, log *slog.Logger) *ScheduledCutoffWorker {
	return &ScheduledCutoffWorker{
		db:  db,
		ai:  aiSvc,
		log: log,
	}
}

func (w *ScheduledCutoffWorker) Work(ctx context.Context, _ *river.Job[ScheduledCutoffArgs]) error {
	rows, err := w.db.Query(ctx, `
		SELECT id, package_tier
		FROM projects
		WHERE archived_at IS NULL
		  AND reporting_cutoff_day = EXTRACT(ISODOW FROM (now() AT TIME ZONE timezone))::smallint
		  AND (
		    package_tier <> 'remote_planner_monthly'
		    OR EXTRACT(DAY FROM (now() AT TIME ZONE timezone)) <= 7
		  )
	`)
	if err != nil {
		return err
	}
	defer rows.Close()

	type dueProject struct {
		id   string
		tier string
	}

	due := make([]dueProject, 0)
	for rows.Next() {
		var p dueProject
		if err := rows.Scan(&p.id, &p.tier); err != nil {
			return err
		}
		due = append(due, p)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	for _, p := range due {
		lookback := 7 * 24 * time.Hour
		if p.tier == "remote_planner_monthly" {
			lookback = 31 * 24 * time.Hour
		}
		since := time.Now().UTC().Add(-lookback).Format(time.RFC3339)

		pack, err := w.ai.RunCutoff(ctx, p.id, sabreai.RunCutoffRequest{Since: &since}, nil)
		if err != nil {
			w.log.Warn("scheduled cutoff skipped or failed",
				slog.String("project_id", p.id),
				slog.Any("error", err),
			)
			continue
		}

		w.log.Info("scheduled cutoff completed",
			slog.String("project_id", p.id),
			slog.Int("proposals", pack.ProposalsCreated),
			slog.Int("events", pack.EventsCreated),
			slog.Int("risks", pack.RisksCreated),
		)
	}

	return nil
}
