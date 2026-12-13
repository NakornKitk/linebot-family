package line

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPushTextMessage(t *testing.T) {
	var gotAuth string
	var gotPayload pushMessageRequest

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/message/push" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		gotAuth = r.Header.Get("Authorization")
		if err := json.NewDecoder(r.Body).Decode(&gotPayload); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	client := NewClient("secret-token", WithBaseURL(srv.URL))
	if err := client.PushTextMessage(context.Background(), "C12345", "hello group"); err != nil {
		t.Fatalf("PushTextMessage unexpected error: %v", err)
	}

	if gotAuth != "Bearer secret-token" {
		t.Fatalf("unexpected auth header: %s", gotAuth)
	}
	if gotPayload.To != "C12345" || len(gotPayload.Messages) != 1 || gotPayload.Messages[0].Text != "hello group" {
		t.Fatalf("unexpected payload: %+v", gotPayload)
	}
}

func TestPushTextMessageErrorResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"message":"Invalid reply token"}`))
	}))
	defer srv.Close()

	client := NewClient("secret-token", WithBaseURL(srv.URL))
	if err := client.PushTextMessage(context.Background(), "C12345", "hello"); err == nil {
		t.Fatal("expected error for HTTP 400 response")
	}
}
