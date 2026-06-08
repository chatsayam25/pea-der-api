package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/der-api/internal/cache"
	"github.com/der-api/internal/config"
	"github.com/der-api/internal/database"
	"github.com/der-api/internal/handlers"
	"github.com/der-api/internal/middleware"
	"github.com/der-api/internal/repository"
	"github.com/der-api/internal/services"
	"github.com/der-api/internal/worker"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func main() {
	// ── Logger ──────────────────────────────────────────────────────────────
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	if os.Getenv("GIN_MODE") != "release" {
		log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})
	}

	// ── Config ──────────────────────────────────────────────────────────────
	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("failed to load config")
	}

	// ── Database ────────────────────────────────────────────────────────────
	db, err := database.New(cfg.Database)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to database")
	}
	defer db.Close()

	if err := database.Migrate(db); err != nil {
		log.Fatal().Err(err).Msg("database migration failed")
	}
	log.Info().Msg("database migrated successfully")

	// ── Redis write buffer (optional) ───────────────────────────────────────
	repo := repository.New(db)
	var svc *services.PQMService
	if cfg.Redis.Enabled() {
		rc, err := cache.New(cfg.Redis)
		if err != nil {
			log.Warn().Err(err).Msg("Redis unavailable — falling back to synchronous writes")
			svc = services.New(repo)
		} else {
			defer rc.Close()
			svc = services.NewWithRedis(repo, rc)
			workerCtx, cancelWorkers := context.WithCancel(context.Background())
			defer cancelWorkers()
			worker.Start(workerCtx, rc, db)
			log.Info().
				Str("host", cfg.Redis.Host).
				Int("port", cfg.Redis.Port).
				Str("prefix", cfg.Redis.Prefix).
				Msg("Redis write buffer enabled")
		}
	} else {
		svc = services.New(repo)
		log.Info().Msg("Redis not configured — using synchronous writes")
	}

	// ── DI wiring ───────────────────────────────────────────────────────────
	handler      := handlers.New(svc)
	eventHandler := handlers.NewEventHandler(svc)
	protHandler  := handlers.NewProtectionHandler(svc)

	// ── Router ──────────────────────────────────────────────────────────────
	gin.SetMode(cfg.Server.GinMode)
	r := gin.New()
	r.Use(middleware.Recovery())
	r.Use(middleware.RequestLogger())

	// Public
	r.GET("/health", handler.HealthCheck)

	// Protected – requires Bearer token + X-API-Key
	v1 := r.Group("/api/v1", middleware.BearerTokenPresent(), middleware.APIKeyAuth(cfg.Auth.APIKey))
	{
		// SCADA data ingestion — measurements (MMXU/MSQI/MHAN/ENERGY/MMET)
		scada := v1.Group("/scada")
		{
			scada.POST("/ingest",        handler.IngestSCADA)
			scada.POST("/ingest/batch",  handler.BatchIngestSCADA)
			// Events — state changes (XCBR/DPST)
			scada.POST("/events",        eventHandler.IngestEvent)
			scada.POST("/events/batch",  eventHandler.BatchIngestEvent)
		}

		// Device registry
		devices := v1.Group("/devices")
		{
			devices.GET("",            handler.ListDevices)
			devices.GET("/:device_id", handler.GetDevice)
			// Latest reading per device
			devices.GET("/:device_id/latest/mmxu",   handler.GetLatestMMXU)
			devices.GET("/:device_id/latest/msqi",   handler.GetLatestMSQI)
			devices.GET("/:device_id/latest/mhan",   handler.GetLatestMHAN)
			devices.GET("/:device_id/latest/energy", handler.GetLatestEnergy)
			devices.GET("/:device_id/latest/mmet",   handler.GetLatestMMET)
			devices.GET("/:device_id/latest/dpst",   eventHandler.GetLatestDPST)
			// Protection configuration (PTOC)
			devices.GET("/:device_id/protection", protHandler.GetProtection)
			devices.PUT("/:device_id/protection", protHandler.PutProtection)
		}

		// Measurements (time-range queries)
		meas := v1.Group("/measurements")
		{
			meas.GET("/mmxu",   handler.GetMMXU)
			meas.GET("/msqi",   handler.GetMSQI)
			meas.GET("/mhan",   handler.GetMHAN)
			meas.GET("/energy", handler.GetEnergy)
			meas.GET("/mmet",   handler.GetMMET)
		}

		// Events (time-range queries)
		evts := v1.Group("/events")
		{
			evts.GET("/xcbr", eventHandler.GetXCBR)
			evts.GET("/dpst", eventHandler.GetDPST)
		}
	}

	// ── HTTP Server ─────────────────────────────────────────────────────────
	srv := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Info().Str("port", cfg.Server.Port).Msg("DER API server started")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("server error")
		}
	}()

	<-quit
	log.Info().Msg("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Error().Err(err).Msg("server forced to shutdown")
	}
	log.Info().Msg("server exited")
}
