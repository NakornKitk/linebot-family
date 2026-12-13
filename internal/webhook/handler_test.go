package webhook

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func signBody(secret string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func TestHandleWebhookSignatureAndGroupIDLog(t *testing.T) {
	gin.SetMode(gin.TestMode)

	var logBuf bytes.Buffer
	logger := log.New(&logBuf, "", 0)

	router := gin.New()
	NewHandler("my-channel-secret", logger).RegisterRoutes(router)

	payload := []byte(`{"destination":"U123","events":[{"type":"message","source":{"type":"group","groupId":"Cgroup999","userId":"Uuser1"}}]}`)

	// Invalid signature should return 401
	reqBad := httptest.NewRequest(http.MethodPost, "/webhook", bytes.NewReader(payload))
	reqBad.Header.Set("X-Line-Signature", "invalid==")
	wBad := httptest.NewRecorder()
	router.ServeHTTP(wBad, reqBad)
	if wBad.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for invalid signature, got %d", wBad.Code)
	}

	// Valid signature should return 200 and log LINE_GROUP_ID
	reqOK := httptest.NewRequest(http.MethodPost, "/webhook", bytes.NewReader(payload))
	reqOK.Header.Set("X-Line-Signature", signBody("my-channel-secret", payload))
	wOK := httptest.NewRecorder()
	router.ServeHTTP(wOK, reqOK)
	if wOK.Code != http.StatusOK {
		t.Fatalf("expected 200 for valid signature, got %d", wOK.Code)
	}
	if !strings.Contains(logBuf.String(), "LINE_GROUP_ID=Cgroup999") {
		t.Fatalf("expected group ID in logs, got %q", logBuf.String())
	}
}
