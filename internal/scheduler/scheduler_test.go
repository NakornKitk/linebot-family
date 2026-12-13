package scheduler

import (
	"context"
	"errors"
	"io"
	"log"
	"path/filepath"
	"testing"
	"time"

	"weather-alert-bot/internal/iqair"
)

type stubFetcher struct {
	data  iqair.AirQualityData
	err   error
	calls int
}

func (f *stubFetcher) FetchAirQuality(ctx context.Context) (iqair.AirQualityData, error) {
	f.calls++
	return f.data, f.err
}

type stubSender struct {
	sentTo   []string
	sentText []string
	err      error
}

func (s *stubSender) PushTextMessage(ctx context.Context, to, text string) error {
	if s.err != nil {
		return s.err
	}
	s.sentTo = append(s.sentTo, to)
	s.sentText = append(s.sentText, text)
	return nil
}

func TestRunOncePreventsDuplicateSameDay(t *testing.T) {
	loc := time.FixedZone("ICT", 7*3600)
	currentTime := time.Date(2026, time.December, 7, 7, 5, 0, 0, loc)
	stateFile := filepath.Join(t.TempDir(), "last_sent.json")

	fetcher := &stubFetcher{
		data: iqair.AirQualityData{City: "Bangkok", Country: "Thailand", AQIUS: 85},
	}
	sender := &stubSender{}

	sched := New(fetcher, sender, Config{
		GroupID:        "Cgroup123",
		ScheduleHour:   7,
		ScheduleMinute: 0,
		Location:       loc,
		StateFile:      stateFile,
		NowFunc:        func() time.Time { return currentTime },
		Logger:         log.New(io.Discard, "", 0),
	})

	if err := sched.RunOnce(context.Background(), false); err != nil {
		t.Fatalf("first RunOnce failed: %v", err)
	}
	if len(sender.sentText) != 1 {
		t.Fatalf("expected 1 message sent, got %d", len(sender.sentText))
	}

	// Second call on same day should skip without calling IQAir or LINE
	if err := sched.RunOnce(context.Background(), false); err != nil {
		t.Fatalf("second RunOnce failed: %v", err)
	}
	if fetcher.calls != 1 || len(sender.sentText) != 1 {
		t.Fatalf("expected duplicate to be skipped; fetcher.calls=%d sent=%d", fetcher.calls, len(sender.sentText))
	}

	// Forced call should send even on same day
	if err := sched.RunOnce(context.Background(), true); err != nil {
		t.Fatalf("forced RunOnce failed: %v", err)
	}
	if len(sender.sentText) != 2 {
		t.Fatalf("expected forced send to increase count to 2, got %d", len(sender.sentText))
	}

	// Next day should send normally
	currentTime = currentTime.Add(24 * time.Hour)
	if err := sched.RunOnce(context.Background(), false); err != nil {
		t.Fatalf("next-day RunOnce failed: %v", err)
	}
	if len(sender.sentText) != 3 {
		t.Fatalf("expected next day send to increase count to 3, got %d", len(sender.sentText))
	}
}

func TestTickWaitsUntilScheduleTimeAndDoesNotRecordOnSendError(t *testing.T) {
	loc := time.FixedZone("ICT", 7*3600)
	currentTime := time.Date(2026, time.December, 7, 6, 59, 0, 0, loc)
	stateFile := filepath.Join(t.TempDir(), "last_sent.json")

	fetcher := &stubFetcher{
		data: iqair.AirQualityData{City: "Bangkok", Country: "Thailand", AQIUS: 42},
	}
	sender := &stubSender{err: errors.New("network error")}

	sched := New(fetcher, sender, Config{
		GroupID:        "Cgroup123",
		ScheduleHour:   7,
		ScheduleMinute: 0,
		Location:       loc,
		StateFile:      stateFile,
		NowFunc:        func() time.Time { return currentTime },
		Logger:         log.New(io.Discard, "", 0),
	})

	// Before 07:00 -> should not even fetch
	sched.tick(context.Background())
	if fetcher.calls != 0 {
		t.Fatalf("expected 0 fetches before 07:00, got %d", fetcher.calls)
	}

	// At 07:00 with send failure -> state must not be recorded, so retry succeeds
	currentTime = time.Date(2026, time.December, 7, 7, 0, 0, 0, loc)
	sched.tick(context.Background())
	if fetcher.calls != 1 {
		t.Fatalf("expected 1 fetch at 07:00, got %d", fetcher.calls)
	}

	sender.err = nil
	sched.tick(context.Background())
	if len(sender.sentText) != 1 {
		t.Fatalf("expected retry after error to succeed, got %d sent", len(sender.sentText))
	}
}
