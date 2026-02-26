package api

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/0x2e/fusion/repo"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

// N8N Webhook URL
const N8NWebhookURL = "http://n8n:5678/webhook/chat"

// ChatAPI handles chat-related endpoints
type ChatAPI struct {
	// Progress channels for SSE
	progressChannels map[string]chan ProgressEvent
	mu               sync.RWMutex
	itemRepo         *repo.Item
}

// NewChatAPI creates a new ChatAPI instance
func NewChatAPI() *ChatAPI {
	return &ChatAPI{
		progressChannels: make(map[string]chan ProgressEvent),
		itemRepo:         repo.NewItem(repo.DB),
	}
}

// ChatRequest represents the incoming chat request from frontend
type ChatRequest struct {
	SessionID    string           `json:"session_id"`
	Message      string           `json:"message" validate:"required"`
	ReferenceIDs []uint           `json:"reference_ids"`
	History      []ChatMessage    `json:"history"`
}

// ChatMessage represents a single message in chat history
type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatReference represents a referenced item with full content
type ChatReference struct {
	ID      uint   `json:"id"`
	Title   string `json:"title"`
	Content string `json:"content"`
	Source  string `json:"source"`
	PubDate string `json:"pub_date"`
}

// N8NRequest represents the request sent to N8N webhook
type N8NRequest struct {
	SessionID   string          `json:"session_id"`
	Message     string          `json:"message"`
	References  []ChatReference `json:"references"`
	History     []ChatMessage   `json:"history"`
	CallbackURL string          `json:"callback_url"`
}

// N8NResponse represents the response from N8N webhook
type N8NResponse struct {
	Success   bool   `json:"success"`
	SessionID string `json:"session_id"`
	Reply     string `json:"reply"`
}

// ChatResponse represents the response sent to frontend
type ChatResponse struct {
	SessionID string `json:"session_id"`
	Reply     string `json:"reply"`
}

// ProgressEvent represents a progress update from N8N
type ProgressEvent struct {
	SessionID string `json:"session_id"`
	Status    string `json:"status"`
	Timestamp int64  `json:"timestamp"`
}

// ProgressRequest represents the incoming progress callback from N8N
type ProgressRequest struct {
	SessionID string `json:"session_id"`
	Status    string `json:"status"`
}

// Chat handles POST /api/chat
func (api *ChatAPI) Chat(c echo.Context) error {
	var req ChatRequest
	if err := bindAndValidate(&req, c); err != nil {
		return err
	}

	// Generate session ID if not provided
	if req.SessionID == "" {
		req.SessionID = uuid.New().String()
	}

	// Get referenced items' full content
	references := make([]ChatReference, 0, len(req.ReferenceIDs))
	if len(req.ReferenceIDs) > 0 {
		items, err := api.itemRepo.BatchGet(req.ReferenceIDs)
		if err == nil {
			for _, item := range items {
				ref := ChatReference{
					ID:      item.ID,
					PubDate: item.PubDate.Format("2006-01-02"),
				}
				if item.Title != nil {
					ref.Title = *item.Title
				}
				if item.Content != nil {
					ref.Content = *item.Content
				}
				if item.Feed.Name != nil {
					ref.Source = *item.Feed.Name
				}
				references = append(references, ref)
			}
		}
	}

	// Build callback URL for progress updates
	scheme := "http"
	if c.Request().TLS != nil {
		scheme = "https"
	}
	callbackURL := scheme + "://" + c.Request().Host + "/api/chat/progress"

	// Prepare N8N request
	n8nReq := N8NRequest{
		SessionID:   req.SessionID,
		Message:     req.Message,
		References:  references,
		History:     req.History,
		CallbackURL: callbackURL,
	}

	// Send request to N8N
	jsonData, err := json.Marshal(n8nReq)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to marshal request")
	}

	resp, err := http.Post(N8NWebhookURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadGateway, "Failed to connect to AI service")
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadGateway, "Failed to read AI response")
	}

	var n8nResp N8NResponse
	if err := json.Unmarshal(body, &n8nResp); err != nil {
		// If N8N returns plain text, use it directly
		return c.JSON(http.StatusOK, ChatResponse{
			SessionID: req.SessionID,
			Reply:     string(body),
		})
	}

	return c.JSON(http.StatusOK, ChatResponse{
		SessionID: n8nResp.SessionID,
		Reply:     n8nResp.Reply,
	})
}

// ReceiveProgress handles POST /api/chat/progress (callback from N8N)
func (api *ChatAPI) ReceiveProgress(c echo.Context) error {
	var req ProgressRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request")
	}

	// Send progress to SSE channel if exists
	api.mu.RLock()
	ch, exists := api.progressChannels[req.SessionID]
	api.mu.RUnlock()

	if exists {
		select {
		case ch <- ProgressEvent{
			SessionID: req.SessionID,
			Status:    req.Status,
			Timestamp: time.Now().UnixMilli(),
		}:
		default:
			// Channel full, skip
		}
	}

	return c.JSON(http.StatusOK, map[string]bool{"ok": true})
}

// StreamProgress handles GET /api/chat/progress/stream/:session_id (SSE)
func (api *ChatAPI) StreamProgress(c echo.Context) error {
	sessionID := c.Param("session_id")
	if sessionID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "session_id is required")
	}

	// Create progress channel
	ch := make(chan ProgressEvent, 10)
	api.mu.Lock()
	api.progressChannels[sessionID] = ch
	api.mu.Unlock()

	// Cleanup on disconnect
	defer func() {
		api.mu.Lock()
		delete(api.progressChannels, sessionID)
		close(ch)
		api.mu.Unlock()
	}()

	// Set SSE headers
	c.Response().Header().Set("Content-Type", "text/event-stream")
	c.Response().Header().Set("Cache-Control", "no-cache")
	c.Response().Header().Set("Connection", "keep-alive")
	c.Response().Header().Set("Access-Control-Allow-Origin", "*")

	// Send initial connection event
	c.Response().Write([]byte("event: connected\ndata: {\"status\": \"connected\"}\n\n"))
	c.Response().Flush()

	// Listen for progress events
	ctx := c.Request().Context()
	for {
		select {
		case <-ctx.Done():
			return nil
		case event, ok := <-ch:
			if !ok {
				return nil
			}
			data, _ := json.Marshal(event)
			c.Response().Write([]byte("event: progress\ndata: " + string(data) + "\n\n"))
			c.Response().Flush()
		case <-time.After(30 * time.Second):
			// Send keepalive
			c.Response().Write([]byte(": keepalive\n\n"))
			c.Response().Flush()
		}
	}
}
