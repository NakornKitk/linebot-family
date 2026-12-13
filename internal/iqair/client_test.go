package iqair

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestFetchAirQualityNearestCityAndCity(t *testing.T) {
	var lastPath string
	var lastQuery string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lastPath = r.URL.Path
		lastQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"status": "success",
			"data": {
				"city": "Bangkok",
				"state": "Bangkok",
				"country": "Thailand",
				"current": {
					"pollution": {
						"ts": "2026-12-07T00:00:00.000Z",
						"aqius": 85,
						"mainus": "p2"
					},
					"weather": {
						"ts": "2026-12-07T00:00:00.000Z",
						"tp": 30,
						"hu": 60
					}
				}
			}
		}`))
	}))
	defer srv.Close()

	client := NewClient("test-key", WithBaseURL(srv.URL))
	data, err := client.FetchAirQuality(context.Background())
	if err != nil {
		t.Fatalf("FetchAirQuality nearest_city error: %v", err)
	}
	if lastPath != "/nearest_city" {
		t.Fatalf("expected /nearest_city, got %s", lastPath)
	}
	if data.City != "Bangkok" || data.AQIUS != 85 {
		t.Fatalf("unexpected data: %+v", data)
	}

	cityClient := NewClient("test-key", WithBaseURL(srv.URL), WithLocation("Bangkok", "Bangkok", "Thailand"))
	_, err = cityClient.FetchAirQuality(context.Background())
	if err != nil {
		t.Fatalf("FetchAirQuality city error: %v", err)
	}
	if lastPath != "/city" || !strings.Contains(lastQuery, "city=Bangkok") {
		t.Fatalf("expected /city with city query, got path=%s query=%s", lastPath, lastQuery)
	}
}

func TestFormatDailyReport(t *testing.T) {
	reportTime := time.Date(2026, time.December, 7, 7, 0, 0, 0, time.UTC)
	msg := FormatDailyReport(AirQualityData{
		City:    "Bangkok",
		Country: "Thailand",
		AQIUS:   85,
	}, reportTime)

	expected := "🌤️ รายงานคุณภาพอากาศประจำวัน\n\n📍 Bangkok, Thailand\n🌫️ AQI: 85\nสถานะ: ปานกลาง\n\n📅 7 ธันวาคม 2026"
	if msg != expected {
		t.Fatalf("unexpected report:\ngot:\n%s\nwant:\n%s", msg, expected)
	}
}
