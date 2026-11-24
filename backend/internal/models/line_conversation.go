package models

// LineIntent is a persisted, validated routing decision, never an expense payload.
type LineIntent struct {
	Kind       string  `json:"kind"`
	Command    string  `json:"command"`
	Reply      string  `json:"reply"`
	Confidence float64 `json:"confidence"`
}
type LineConversationMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}
type LineConversation struct {
	History     []LineConversationMessage `json:"history"`
	LastCommand string                    `json:"last_command"`
}
