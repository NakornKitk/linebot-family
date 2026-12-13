package webhook

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Handler processes incoming LINE Messaging API webhook requests.
type Handler struct {
	channelSecret string
	logger        *log.Logger
}

// NewHandler creates a webhook handler using the given LINE channel secret.
func NewHandler(channelSecret string, logger *log.Logger) *Handler {
	if logger == nil {
		logger = log.Default()
	}
	return &Handler{
		channelSecret: channelSecret,
		logger:        logger,
	}
}

type webhookPayload struct {
	Destination string         `json:"destination"`
	Events      []webhookEvent `json:"events"`
}

type webhookEvent struct {
	Type    string        `json:"type"`
	Source  eventSource   `json:"source"`
	Message *eventMessage `json:"message,omitempty"`
}

type eventSource struct {
	Type    string `json:"type"`
	UserID  string `json:"userId,omitempty"`
	GroupID string `json:"groupId,omitempty"`
	RoomID  string `json:"roomId,omitempty"`
}

type eventMessage struct {
	ID   string `json:"id"`
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
}

// RegisterRoutes attaches healthcheck and LINE webhook routes to a Gin engine.
func (h *Handler) RegisterRoutes(r *gin.Engine) {
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	r.POST("/webhook", h.HandleWebhook)
}

// HandleWebhook validates the LINE signature, parses events, and logs group IDs.
func (h *Handler) HandleWebhook(c *gin.Context) {
	if h.channelSecret == "" {
		h.logger.Println("webhook rejected: LINE_CHANNEL_SECRET is not configured")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "webhook secret not configured"})
		return
	}

	body, err := io.ReadAll(io.LimitReader(c.Request.Body, 1<<20))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to read request body"})
		return
	}

	signature := c.GetHeader("X-Line-Signature")
	if signature == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing X-Line-Signature header"})
		return
	}

	if !VerifySignature(h.channelSecret, body, signature) {
		h.logger.Println("webhook rejected: invalid X-Line-Signature")
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid signature"})
		return
	}

	var payload webhookPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON payload"})
		return
	}

	for _, ev := range payload.Events {
		h.logEvent(ev)
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *Handler) logEvent(ev webhookEvent) {
	switch ev.Source.Type {
	case "group":
		h.logger.Printf("LINE event type=%s source=group LINE_GROUP_ID=%s userId=%s", ev.Type, ev.Source.GroupID, ev.Source.UserID)
	case "room":
		h.logger.Printf("LINE event type=%s source=room roomId=%s userId=%s", ev.Type, ev.Source.RoomID, ev.Source.UserID)
	default:
		h.logger.Printf("LINE event type=%s source=%s userId=%s", ev.Type, ev.Source.Type, ev.Source.UserID)
	}
}

// VerifySignature validates a LINE webhook X-Line-Signature header against raw body bytes.
func VerifySignature(channelSecret string, body []byte, signature string) bool {
	decodedSig, err := base64.StdEncoding.DecodeString(signature)
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, []byte(channelSecret))
	mac.Write(body)
	expected := mac.Sum(nil)
	return hmac.Equal(decodedSig, expected)
}
