package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"

	"github.com/joho/godotenv"
)

// Config holds runtime configuration loaded from environment variables.
type Config struct {
	IQAirAPIKey            string
	IQAirCity              string
	IQAirState             string
	IQAirCountry           string
	LineChannelAccessToken string
	LineChannelSecret      string
	LineGroupID            string
	Port                   string
	ScheduleHour           int
	ScheduleMinute         int
	Location               *time.Location
	StateFile              string
}

// Load reads environment variables (optionally from .env) and applies defaults.
func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("load .env: %w", err)
	}

	port := getEnvDefault("PORT", "8080")
	if _, err := strconv.Atoi(port); err != nil {
		return nil, fmt.Errorf("invalid PORT %q: %w", port, err)
	}

	tzName := getEnvDefault("TIMEZONE", "Asia/Bangkok")
	loc, err := time.LoadLocation(tzName)
	if err != nil {
		return nil, fmt.Errorf("load timezone %q: %w", tzName, err)
	}

	scheduleStr := getEnvDefault("SCHEDULE_TIME", "07:00")
	hour, minute, err := parseScheduleTime(scheduleStr)
	if err != nil {
		return nil, err
	}

	return &Config{
		IQAirAPIKey:            strings.TrimSpace(os.Getenv("IQAIR_API_KEY")),
		IQAirCity:              strings.TrimSpace(os.Getenv("IQAIR_CITY")),
		IQAirState:             strings.TrimSpace(os.Getenv("IQAIR_STATE")),
		IQAirCountry:           strings.TrimSpace(os.Getenv("IQAIR_COUNTRY")),
		LineChannelAccessToken: strings.TrimSpace(os.Getenv("LINE_CHANNEL_ACCESS_TOKEN")),
		LineChannelSecret:      strings.TrimSpace(os.Getenv("LINE_CHANNEL_SECRET")),
		LineGroupID:            strings.TrimSpace(os.Getenv("LINE_GROUP_ID")),
		Port:                   port,
		ScheduleHour:           hour,
		ScheduleMinute:         minute,
		Location:               loc,
		StateFile:              getEnvDefault("STATE_FILE", "data/last_sent.json"),
	}, nil
}

// ValidateForScheduler ensures all credentials required for daily AQI reports are set.
func (c *Config) ValidateForScheduler() error {
	var missing []string
	if c.IQAirAPIKey == "" {
		missing = append(missing, "IQAIR_API_KEY")
	}
	if c.LineChannelAccessToken == "" {
		missing = append(missing, "LINE_CHANNEL_ACCESS_TOKEN")
	}
	if c.LineGroupID == "" {
		missing = append(missing, "LINE_GROUP_ID")
	}
	if len(missing) > 0 {
		return fmt.Errorf("missing required config for scheduler: %s", strings.Join(missing, ", "))
	}
	return nil
}

// ValidateForWebhook ensures LINE_CHANNEL_SECRET is configured for signature verification.
func (c *Config) ValidateForWebhook() error {
	if c.LineChannelSecret == "" {
		return errors.New("missing required config for webhook: LINE_CHANNEL_SECRET")
	}
	return nil
}

func getEnvDefault(key, fallback string) string {
	val := strings.TrimSpace(os.Getenv(key))
	if val == "" {
		return fallback
	}
	return val
}

func parseScheduleTime(value string) (int, int, error) {
	parts := strings.Split(value, ":")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("invalid SCHEDULE_TIME %q: expected HH:MM", value)
	}
	hour, err := strconv.Atoi(parts[0])
	if err != nil || hour < 0 || hour > 23 {
		return 0, 0, fmt.Errorf("invalid SCHEDULE_TIME hour in %q", value)
	}
	minute, err := strconv.Atoi(parts[1])
	if err != nil || minute < 0 || minute > 59 {
		return 0, 0, fmt.Errorf("invalid SCHEDULE_TIME minute in %q", value)
	}
	return hour, minute, nil
}
