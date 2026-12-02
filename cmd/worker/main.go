package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"
	"time"

	"github.com/riverqueue/river"

	"sabree/internal/config"
	"sabree/internal/infrastructure/ai"
	"sabree/internal/infrastructure/database/postgres"
	"sabree/internal/infrastructure/mailer"
	"sabree/internal/infrastructure/queue"
	"sabree/internal/jobs"
	"sabree/internal/modules/sabreai"
	"sabree/internal/shared/logger"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	appLog := logger.New(cfg.AppEnv)

	pool, err := postgres.New(ctx, cfg.PostgresDSN)
	if err != nil {
		log.Fatalf("connect postgres: %v", err)
	}
	defer pool.Close()

	if err := queue.Migrate(ctx, pool); err != nil {
		log.Fatalf("migrate river queue: %v", err)
	}

	mail := mailer.New(cfg.ResendAPIKey, cfg.MailFrom, appLog)
	aiClient := ai.NewClient(
		cfg.AIBaseURL,
		cfg.AIAPIKey,
		cfg.AIModelSol,
		cfg.AIModelLuna,
		cfg.AIModelAstra,
		cfg.AIModelTranscribe,
	)

	aiRepo := sabreai.NewRepository(pool)
	aiSvc := sabreai.NewService(aiRepo, aiClient)

	workers := river.NewWorkers()
	river.AddWorker(workers, jobs.NewSendEmailWorker(mail))
	river.AddWorker(workers, jobs.NewTranscribeAudioWorker(pool, aiClient))
	river.AddWorker(workers, jobs.NewScheduledCutoffWorker(pool, aiSvc, appLog))

	cutoffSchedule := river.NewPeriodicJob(
		river.PeriodicInterval(24*time.Hour),
		func() (river.JobArgs, *river.InsertOpts) {
			return jobs.ScheduledCutoffArgs{}, nil
		},
		nil,
	)

	client, err := queue.NewClient(pool, workers, 20, cutoffSchedule)
	if err != nil {
		log.Fatalf("init queue client: %v", err)
	}

	if err := client.Start(ctx); err != nil {
		log.Fatalf("start worker: %v", err)
	}
	appLog.Info("river worker started")

	<-ctx.Done()
	appLog.Info("river worker shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := client.Stop(shutdownCtx); err != nil {
		log.Fatalf("stop worker: %v", err)
	}
}
