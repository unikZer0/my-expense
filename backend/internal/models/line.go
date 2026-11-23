package models

import (
	"encoding/json"
	"errors"
	"time"
)

var (
	ErrLineUnavailable       = errors.New("LINE Messaging is not configured")
	ErrLineNotLinked         = errors.New("LINE messaging account is not linked")
	ErrLineConflict          = errors.New("LINE messaging account already linked")
	ErrLineCode              = errors.New("LINE linking code invalid or expired")
	ErrLineAction            = errors.New("LINE action invalid or expired")
	ErrLineLease             = errors.New("LINE job lease lost")
	ErrLineDelivery          = errors.New("LINE delivery temporarily unavailable")
	ErrLineDeliveryPermanent = errors.New("LINE delivery rejected")
	ErrAIDraftCancelled      = errors.New("AI draft cancelled")
)

type PlatformAccount struct {
	ID        string    `json:"id"`
	UserID    string    `json:"-"`
	Platform  string    `json:"platform"`
	Subject   string    `json:"-"`
	CreatedAt time.Time `json:"created_at"`
}
type LineLinkCode struct {
	Code      string    `json:"link_code"`
	ExpiresAt time.Time `json:"expires_at"`
	ExpiresIn int       `json:"expires_in"`
}

type LineSavedBatch struct {
	DraftID   string
	Timezone  string
	Expenses  []Expense
	ExpiresAt time.Time
	Undone    bool
}
type LineEvent struct {
	ID        string `json:"webhookEventId"`
	Type      string `json:"type"`
	Timestamp int64  `json:"timestamp"`
	Source    struct {
		Type   string `json:"type"`
		UserID string `json:"userId"`
	} `json:"source"`
	Message struct {
		Type string `json:"type"`
		ID   string `json:"id"`
		Text string `json:"text"`
	} `json:"message"`
	Postback struct {
		Data string `json:"data"`
	} `json:"postback"`
}
type LineJob struct {
	ID, Lease                   string
	Attempts                    int
	Event                       LineEvent
	AccountID, OwnerID, DraftID string
}
type LineOutbox struct {
	ID, Lease, Subject, AccountID string
	Attempts                      int
	Messages                      json.RawMessage
}
type LineAction struct {
	Hash, Kind, DraftID, AccountID string
	ExpiresAt                      time.Time
}
type LineDelivery struct {
	Subject, AccountID string
	Messages           json.RawMessage
	Actions            []LineAction
}
