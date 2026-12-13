package scheduler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"weather-alert-bot/internal/iqair"
)

// AirQualityFetcher fetches air quality data from an upstream provider.
type AirQualityFetcher interface {
	FetchAirQuality(ctx context.Context) (iqair.AirQualityData, error)
}

// MessageSender delivers a formatted text report to a target LINE recipient.
type MessageSender interface {
	PushTextMessage(ctx context.Context, to, text string) error
}

// Scheduler runs a daily AQI report check and prevents duplicate sends on the same day.
type Scheduler struct {
	fetcher      AirQualityFetcher
	sender       MessageSender
	groupID      string
	scheduleHour int
	scheduleMin  int
	location     *time.Location
	stateFile    string
	nowFunc      func() time.Time
	logger       *log.Logger
}

// Config configures a Scheduler instance.
type Config struct {
	GroupID        string
	ScheduleHour   int
	ScheduleMinute int
	Location       *time.Location
	StateFile      string
	NowFunc        func() time.Time
	Logger         *log.Logger
}

type sendState struct {
	LastSentDate string    `json:"last_sent_date"`
	SentAt       time.Time `json:"sent_at"`
}

// New creates a daily report Scheduler.
func New(fetcher AirQualityFetcher, sender MessageSender, cfg Config) *Scheduler {
	loc := cfg.Location
	if loc == nil {
		loc = time.UTC
	}
	nowFunc := cfg.NowFunc
	if nowFunc == nil {
		nowFunc = time.Now
	}
	logger := cfg.Logger
	if logger == nil {
		logger = log.Default()
	}
	stateFile := cfg.StateFile
	if stateFile == "" {
		stateFile = filepath.Join("data", "last_sent.json")
	}
	return &Scheduler{
		fetcher:      fetcher,
		sender:       sender,
		groupID:      cfg.GroupID,
		scheduleHour: cfg.ScheduleHour,
		scheduleMin:  cfg.ScheduleMinute,
		location:     loc,
		stateFile:    stateFile,
		nowFunc:      nowFunc,
		logger:       logger,
	}
}

// Start polls on a 30-second interval and triggers the daily report once per day
// after the configured schedule time, continuing until ctx is cancelled.
func (s *Scheduler) Start(ctx context.Context) {
	s.logger.Printf("scheduler started: daily report at %02d:%02d (%s)", s.scheduleHour, s.scheduleMin, s.location.String())

	s.tick(ctx)

	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			s.logger.Println("scheduler stopped")
			return
		case <-ticker.C:
			s.tick(ctx)
		}
	}
}

func (s *Scheduler) tick(ctx context.Context) {
	now := s.nowFunc().In(s.location)
	scheduledToday := time.Date(now.Year(), now.Month(), now.Day(), s.scheduleHour, s.scheduleMin, 0, 0, s.location)
	if now.Before(scheduledToday) {
		return
	}

	if err := s.RunOnce(ctx, false); err != nil {
		s.logger.Printf("daily report failed: %v", err)
	}
}

// RunOnce fetches current air quality, formats a Thai report, and pushes it to the LINE group.
// Unless force is true, it skips sending if a report was already sent today.
func (s *Scheduler) RunOnce(ctx context.Context, force bool) error {
	now := s.nowFunc().In(s.location)
	today := now.Format("2006-01-02")

	if !force {
		sent, err := s.alreadySentOn(today)
		if err != nil {
			return fmt.Errorf("check send state: %w", err)
		}
		if sent {
			s.logger.Printf("daily report already sent for %s; skipping duplicate", today)
			return nil
		}
	}

	data, err := s.fetcher.FetchAirQuality(ctx)
	if err != nil {
		return fmt.Errorf("fetch air quality: %w", err)
	}

	message := iqair.FormatDailyReport(data, now)
	if err := s.sender.PushTextMessage(ctx, s.groupID, message); err != nil {
		return fmt.Errorf("send line message: %w", err)
	}

	if err := s.recordSent(today, now); err != nil {
		return fmt.Errorf("save send state (message was sent): %w", err)
	}

	s.logger.Printf("daily report sent successfully for %s (city=%s, aqi=%d)", today, data.City, data.AQIUS)
	return nil
}

func (s *Scheduler) alreadySentOn(dateStr string) (bool, error) {
	raw, err := os.ReadFile(s.stateFile)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		return false, err
	}
	var st sendState
	if err := json.Unmarshal(raw, &st); err != nil {
		return false, err
	}
	return st.LastSentDate == dateStr, nil
}

func (s *Scheduler) recordSent(dateStr string, sentAt time.Time) error {
	dir := filepath.Dir(s.stateFile)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}

	payload, err := json.MarshalIndent(sendState{
		LastSentDate: dateStr,
		SentAt:       sentAt,
	}, "", "  ")
	if err != nil {
		return err
	}

	tmpFile := s.stateFile + ".tmp"
	if err := os.WriteFile(tmpFile, payload, 0o644); err != nil {
		return err
	}
	return os.Rename(tmpFile, s.stateFile)
}
