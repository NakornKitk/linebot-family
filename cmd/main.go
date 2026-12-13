package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"weather-alert-bot/internal/config"
	"weather-alert-bot/internal/iqair"
	"weather-alert-bot/internal/line"
	"weather-alert-bot/internal/scheduler"
	"weather-alert-bot/internal/webhook"
)

func main() {
	runOnce := flag.Bool("run-once", false, "Fetch AQI and send daily report once, then exit")
	force := flag.Bool("force", false, "Bypass duplicate-send guard when using -run-once")
	flag.Parse()

	logger := log.New(os.Stdout, "[weather-alert-bot] ", log.LstdFlags)

	cfg, err := config.Load()
	if err != nil {
		logger.Fatalf("configuration error: %v", err)
	}

	iqairClient := iqair.NewClient(
		cfg.IQAirAPIKey,
		iqair.WithLocation(cfg.IQAirCity, cfg.IQAirState, cfg.IQAirCountry),
	)
	lineClient := line.NewClient(cfg.LineChannelAccessToken)

	sched := scheduler.New(iqairClient, lineClient, scheduler.Config{
		GroupID:        cfg.LineGroupID,
		ScheduleHour:   cfg.ScheduleHour,
		ScheduleMinute: cfg.ScheduleMinute,
		Location:       cfg.Location,
		StateFile:      cfg.StateFile,
		Logger:         logger,
	})

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if *runOnce {
		if err := cfg.ValidateForScheduler(); err != nil {
			logger.Fatalf("cannot run report: %v", err)
		}
		runCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		if err := sched.RunOnce(runCtx, *force); err != nil {
			logger.Fatalf("run-once failed: %v", err)
		}
		return
	}

	if err := cfg.ValidateForWebhook(); err != nil {
		logger.Printf("warning: %v", err)
	}

	if err := cfg.ValidateForScheduler(); err != nil {
		logger.Printf("scheduler disabled (%v); webhook server will still run to help capture LINE_GROUP_ID", err)
	} else {
		go sched.Start(ctx)
	}

	router := gin.Default()
	webhookHandler := webhook.NewHandler(cfg.LineChannelSecret, logger)
	webhookHandler.RegisterRoutes(router)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		logger.Printf("HTTP server listening on http://localhost:%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()
	logger.Println("shutting down...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Printf("server shutdown error: %v", err)
	}
}
