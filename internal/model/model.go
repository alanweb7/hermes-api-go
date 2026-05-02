package model

import "time"

type ResponseStatus string

const (
	StatusQueued    ResponseStatus = "queued"
	StatusStarted   ResponseStatus = "started"
	StatusCompleted ResponseStatus = "completed"
	StatusFailed    ResponseStatus = "failed"
)

type Response struct {
	ID          string         `json:"id"`
	Object      string         `json:"object"`
	Model       string         `json:"model"`
	Mode        string         `json:"mode,omitempty"`
	Input       string         `json:"-"`
	Status      ResponseStatus `json:"status"`
	SessionID   string         `json:"session_id"`
	Created     int64          `json:"created"`
	OutputText  string         `json:"output_text,omitempty"`
	Error       string         `json:"error,omitempty"`
	CallbackURL string         `json:"-"`
	Metadata    map[string]any `json:"metadata,omitempty"`
}

type Session struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Created int64  `json:"created"`
}

type CallbackEvent struct {
	ID      string         `json:"id"`
	Type    string         `json:"type"`
	Created int64          `json:"created"`
	Data    map[string]any `json:"data"`
}

type CreateResponseRequest struct {
	Model       string         `json:"model"`
	Mode        string         `json:"mode,omitempty"`
	Input       string         `json:"input"`
	SessionID   string         `json:"session_id,omitempty"`
	CallbackURL string         `json:"callback_url,omitempty"`
	Metadata    map[string]any `json:"metadata,omitempty"`
}

type CreateSessionRequest struct {
	ID string `json:"id,omitempty"`
}

type QueueItem struct {
	ResponseID string
	CreatedAt  time.Time
}
