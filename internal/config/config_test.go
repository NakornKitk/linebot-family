package config

import "testing"

func TestLoadDefaultsAndValidation(t *testing.T) {
	t.Setenv("PORT", "")
	t.Setenv("SCHEDULE_TIME", "")
	t.Setenv("TIMEZONE", "")
	t.Setenv("STATE_FILE", "")
	t.Setenv("IQAIR_API_KEY", "iq-key")
	t.Setenv("LINE_CHANNEL_ACCESS_TOKEN", "line-token")
	t.Setenv("LINE_CHANNEL_SECRET", "line-secret")
	t.Setenv("LINE_GROUP_ID", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}
	if cfg.Port != "8080" {
		t.Fatalf("expected default port 8080, got %s", cfg.Port)
	}
	if cfg.ScheduleHour != 7 || cfg.ScheduleMinute != 0 {
		t.Fatalf("expected default schedule 07:00, got %02d:%02d", cfg.ScheduleHour, cfg.ScheduleMinute)
	}
	if cfg.Location.String() != "Asia/Bangkok" {
		t.Fatalf("expected Asia/Bangkok timezone, got %s", cfg.Location.String())
	}
	if err := cfg.ValidateForWebhook(); err != nil {
		t.Fatalf("expected webhook config to be valid: %v", err)
	}
	if err := cfg.ValidateForScheduler(); err == nil {
		t.Fatal("expected ValidateForScheduler to fail when LINE_GROUP_ID is empty")
	}
}

func TestLoadInvalidScheduleTime(t *testing.T) {
	t.Setenv("SCHEDULE_TIME", "25:99")
	if _, err := Load(); err == nil {
		t.Fatal("expected error for invalid SCHEDULE_TIME")
	}
}
