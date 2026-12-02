package app

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"sabree/internal/config"
	"sabree/internal/infrastructure/ai"
	"sabree/internal/infrastructure/database/postgres"
	"sabree/internal/infrastructure/mailer"
	"sabree/internal/infrastructure/parser"
	"sabree/internal/infrastructure/queue"
	"sabree/internal/infrastructure/storage"
	"sabree/internal/jobs"
	"sabree/internal/middleware"
	"sabree/internal/modules/analysis"
	"sabree/internal/modules/auth"
	"sabree/internal/modules/events"
	"sabree/internal/modules/evidence"
	"sabree/internal/modules/health"
	"sabree/internal/modules/hello"
	"sabree/internal/modules/inbound"
	"sabree/internal/modules/leads"
	"sabree/internal/modules/notifications"
	"sabree/internal/modules/organization"
	"sabree/internal/modules/programme"
	"sabree/internal/modules/projects"
	"sabree/internal/modules/reports"
	"sabree/internal/modules/review"
	"sabree/internal/modules/risks"
	"sabree/internal/modules/sabreai"
	"sabree/internal/modules/scenarios"
	"sabree/internal/modules/user"
	"sabree/internal/server"
	"sabree/internal/shared/logger"
)

type App struct {
	cfg    *config.Config
	log    *slog.Logger
	pg     *pgxpool.Pool
	router *server.Router
	srv    *server.Server
}

func New(ctx context.Context, cfg *config.Config) (*App, error) {
	log := logger.New(cfg.AppEnv)

	pg, err := postgres.New(ctx, cfg.PostgresDSN)
	if err != nil {
		return nil, err
	}
	log.Info("postgres connected")

	router := server.NewRouter(cfg.GinMode)
	router.Use(
		middleware.RequestID(log),
		middleware.Logger(),
		middleware.CORS(cfg.CORSAllowedOrigins),
	)

	mail := mailer.New(cfg.ResendAPIKey, cfg.MailFrom, log)
	store := storage.NewS3Store(
		cfg.StorageEndpoint,
		cfg.StorageRegion,
		cfg.StorageBucket,
		cfg.StorageAccessKeyID,
		cfg.StorageSecretAccessKey,
	)
	aiClient := ai.NewClient(
		cfg.AIBaseURL,
		cfg.AIAPIKey,
		cfg.AIModelSol,
		cfg.AIModelLuna,
		cfg.AIModelAstra,
		cfg.AIModelTranscribe,
	)

	authRepo := auth.NewRepository(pg)
	authSvc := auth.NewService(authRepo, mail, cfg.FrontendURL, cfg.JWTRefreshTTL)
	authHandler := auth.NewHandler(authSvc, cfg.AppEnv == "production")
	authMW := middleware.Auth(authSvc.ValidateToken)

	userRepo := user.NewRepository(pg)
	userSvc := user.NewService(userRepo)
	userHandler := user.NewHandler(userSvc)

	orgRepo := organization.NewRepository(pg)
	orgSvc := organization.NewService(orgRepo)
	orgHandler := organization.NewHandler(orgSvc)

	projectRepo := projects.NewRepository(pg)
	projectSvc := projects.NewService(projectRepo)
	projectHandler := projects.NewHandler(projectSvc)

	progParser := parser.NewCompositeParser(cfg.MPXJParserURL)

	programmeRepo := programme.NewRepository(pg)
	programmeSvc := programme.NewService(programmeRepo, progParser)
	programmeHandler := programme.NewHandler(programmeSvc)

	eventRepo := events.NewRepository(pg)
	eventSvc := events.NewService(eventRepo)
	eventHandler := events.NewHandler(eventSvc)

	riskRepo := risks.NewRepository(pg)
	riskSvc := risks.NewService(riskRepo)
	riskHandler := risks.NewHandler(riskSvc)

	evidenceRepo := evidence.NewRepository(pg)
	evidenceSvc := evidence.NewService(evidenceRepo, store)
	evidenceHandler := evidence.NewHandler(evidenceSvc)

	var enqueueAudio inbound.AudioEnqueuer
	if queueClient, qErr := queue.NewClient(pg, nil, 0); qErr == nil {
		enqueueAudio = func(jobCtx context.Context, projectID, evidenceItemID, filename, audioBase64 string) error {
			_, err := queueClient.Insert(jobCtx, jobs.TranscribeAudioArgs{
				ProjectID:      projectID,
				EvidenceItemID: evidenceItemID,
				Filename:       filename,
				AudioBase64:    audioBase64,
			}, nil)
			return err
		}
	}

	inboundRepo := inbound.NewRepository(pg)
	inboundSvc := inbound.NewService(inboundRepo, store, enqueueAudio)
	inboundHandler := inbound.NewHandler(inboundSvc, cfg.InboundWebhookSecret)

	aiRepo := sabreai.NewRepository(pg)
	aiSvc := sabreai.NewService(aiRepo, aiClient)
	aiHandler := sabreai.NewHandler(aiSvc)

	reviewRepo := review.NewRepository(pg)
	reviewSvc := review.NewService(reviewRepo)
	reviewHandler := review.NewHandler(reviewSvc)

	scenarioRepo := scenarios.NewRepository(pg)
	scenarioSvc := scenarios.NewService(scenarioRepo)
	scenarioHandler := scenarios.NewHandler(scenarioSvc)

	reportRepo := reports.NewRepository(pg)
	reportSvc := reports.NewService(reportRepo)
	reportHandler := reports.NewHandler(reportSvc)

	analysisRepo := analysis.NewRepository(pg)
	analysisSvc := analysis.NewService(analysisRepo)
	analysisHandler := analysis.NewHandler(analysisSvc)

	notifRepo := notifications.NewRepository(pg)
	notifSvc := notifications.NewService(notifRepo)
	notifHandler := notifications.NewHandler(notifSvc)

	leadRepo := leads.NewRepository(pg)
	leadSvc := leads.NewService(leadRepo)
	leadHandler := leads.NewHandler(leadSvc)

	healthHandler := health.NewHandler(pg)
	helloHandler := hello.NewHandler()
	router.V1(
		healthHandler.RegisterRoutes,
		helloHandler.RegisterRoutes,
		authHandler.RegisterRoutes(authMW),
		userHandler.RegisterRoutes(authMW),
		orgHandler.RegisterRoutes(authMW),
		projectHandler.RegisterRoutes(authMW),
		programmeHandler.RegisterRoutes(authMW, projectRepo.GetMembership),
		eventHandler.RegisterRoutes(authMW, projectRepo.GetMembership),
		riskHandler.RegisterRoutes(authMW, projectRepo.GetMembership),
		evidenceHandler.RegisterRoutes(authMW, projectRepo.GetMembership),
		reviewHandler.RegisterRoutes(authMW, projectRepo.GetMembership),
		scenarioHandler.RegisterRoutes(authMW, projectRepo.GetMembership),
		reportHandler.RegisterRoutes(authMW, projectRepo.GetMembership),
		analysisHandler.RegisterRoutes(authMW, projectRepo.GetMembership),
		notifHandler.RegisterRoutes(authMW, projectRepo.GetMembership),
		leadHandler.RegisterRoutes(authMW),
		inboundHandler.RegisterRoutes,
		aiHandler.RegisterRoutes(authMW, projectRepo.GetMembership),
	)

	srv := server.New(cfg.Addr(), router.Engine())

	return &App{
		cfg:    cfg,
		log:    log,
		pg:     pg,
		router: router,
		srv:    srv,
	}, nil
}

func (a *App) Run(ctx context.Context) error {
	errCh := make(chan error, 1)

	go func() {
		a.log.Info("http server starting", slog.String("addr", a.cfg.Addr()), slog.String("env", a.cfg.AppEnv))
		errCh <- a.srv.Start()
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		a.log.Info("shutting down gracefully")
		return a.Close()
	}
}

func (a *App) Close() error {
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var firstErr error
	if err := a.srv.Shutdown(shutdownCtx); err != nil {
		firstErr = fmt.Errorf("shutdown http server: %w", err)
	}

	if a.pg != nil {
		a.pg.Close()
	}

	return firstErr
}
