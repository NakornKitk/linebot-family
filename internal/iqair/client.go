package iqair

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const defaultBaseURL = "https://api.airvisual.com/v2"

// Client fetches air quality data from the IQAir AirVisual API.
type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
	city       string
	state      string
	country    string
}

// Option configures optional IQAir Client settings.
type Option func(*Client)

// WithBaseURL overrides the default IQAir API base URL (useful in tests).
func WithBaseURL(baseURL string) Option {
	return func(c *Client) {
		c.baseURL = strings.TrimRight(baseURL, "/")
	}
}

// WithHTTPClient overrides the default HTTP client.
func WithHTTPClient(httpClient *http.Client) Option {
	return func(c *Client) {
		if httpClient != nil {
			c.httpClient = httpClient
		}
	}
}

// WithLocation configures a specific city/state/country instead of nearest_city.
func WithLocation(city, state, country string) Option {
	return func(c *Client) {
		c.city = strings.TrimSpace(city)
		c.state = strings.TrimSpace(state)
		c.country = strings.TrimSpace(country)
	}
}

// NewClient constructs an IQAir API client.
func NewClient(apiKey string, opts ...Option) *Client {
	c := &Client{
		apiKey:  apiKey,
		baseURL: defaultBaseURL,
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// AirQualityData represents the normalized fields extracted from IQAir's response.
type AirQualityData struct {
	City        string
	State       string
	Country     string
	AQIUS       int
	MainUS      string
	Temperature int
	Humidity    int
	Timestamp   time.Time
}

type apiResponse struct {
	Status string `json:"status"`
	Data   struct {
		City    string `json:"city"`
		State   string `json:"state"`
		Country string `json:"country"`
		Current struct {
			Pollution struct {
				TS     time.Time `json:"ts"`
				AQIUS  int       `json:"aqius"`
				MainUS string    `json:"mainus"`
			} `json:"pollution"`
			Weather struct {
				TS time.Time `json:"ts"`
				TP int       `json:"tp"`
				HU int       `json:"hu"`
			} `json:"weather"`
		} `json:"current"`
		Message string `json:"message"`
	} `json:"data"`
}

// FetchAirQuality calls /v2/city (when city, state, country are all set) or /v2/nearest_city.
func (c *Client) FetchAirQuality(ctx context.Context) (AirQualityData, error) {
	endpoint, err := c.buildEndpoint()
	if err != nil {
		return AirQualityData{}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return AirQualityData{}, fmt.Errorf("create iqair request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return AirQualityData{}, fmt.Errorf("call iqair api: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return AirQualityData{}, fmt.Errorf("read iqair response: %w", err)
	}

	var parsed apiResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return AirQualityData{}, fmt.Errorf("decode iqair response (status %d): %w", resp.StatusCode, err)
	}

	if resp.StatusCode != http.StatusOK || parsed.Status != "success" {
		return AirQualityData{}, fmt.Errorf("iqair api error (http %d, status %q): %s", resp.StatusCode, parsed.Status, parsed.Data.Message)
	}

	return AirQualityData{
		City:        parsed.Data.City,
		State:       parsed.Data.State,
		Country:     parsed.Data.Country,
		AQIUS:       parsed.Data.Current.Pollution.AQIUS,
		MainUS:      parsed.Data.Current.Pollution.MainUS,
		Temperature: parsed.Data.Current.Weather.TP,
		Humidity:    parsed.Data.Current.Weather.HU,
		Timestamp:   parsed.Data.Current.Pollution.TS,
	}, nil
}

func (c *Client) buildEndpoint() (string, error) {
	if c.apiKey == "" {
		return "", fmt.Errorf("iqair api key is empty")
	}

	params := url.Values{}
	params.Set("key", c.apiKey)

	path := "/nearest_city"
	if c.city != "" && c.state != "" && c.country != "" {
		path = "/city"
		params.Set("city", c.city)
		params.Set("state", c.state)
		params.Set("country", c.country)
	}

	return fmt.Sprintf("%s%s?%s", c.baseURL, path, params.Encode()), nil
}

var thaiMonths = [...]string{
	"",
	"มกราคม",
	"กุมภาพันธ์",
	"มีนาคม",
	"เมษายน",
	"พฤษภาคม",
	"มิถุนายน",
	"กรกฎาคม",
	"สิงหาคม",
	"กันยายน",
	"ตุลาคม",
	"พฤศจิกายน",
	"ธันวาคม",
}

// AQIStatusThai maps US EPA AQI values to human-readable Thai air quality categories.
func AQIStatusThai(aqi int) string {
	switch {
	case aqi <= 50:
		return "ดีมาก"
	case aqi <= 100:
		return "ปานกลาง"
	case aqi <= 150:
		return "เริ่มมีผลกระทบต่อกลุ่มเสี่ยง"
	case aqi <= 200:
		return "มีผลกระทบต่อสุขภาพ"
	case aqi <= 300:
		return "มีผลกระทบต่อสุขภาพมาก"
	default:
		return "อันตราย"
	}
}

// FormatThaiDate formats a time as "7 ธันวาคม 2026".
func FormatThaiDate(t time.Time) string {
	return fmt.Sprintf("%d %s %d", t.Day(), thaiMonths[t.Month()], t.Year())
}

// FormatDailyReport builds the Thai daily AQI report message for LINE.
func FormatDailyReport(data AirQualityData, reportTime time.Time) string {
	location := formatLocation(data.City, data.Country)
	return fmt.Sprintf(
		"🌤️ รายงานคุณภาพอากาศประจำวัน\n\n📍 %s\n🌫️ AQI: %d\nสถานะ: %s\n\n📅 %s",
		location,
		data.AQIUS,
		AQIStatusThai(data.AQIUS),
		FormatThaiDate(reportTime),
	)
}

func formatLocation(city, country string) string {
	switch {
	case city != "" && country != "":
		return fmt.Sprintf("%s, %s", city, country)
	case city != "":
		return city
	case country != "":
		return country
	default:
		return "ไม่ทราบตำแหน่ง"
	}
}
