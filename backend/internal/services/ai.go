package services

import (
	"context"
	"encoding/json"
	"strings"
)

type AIService struct {
	Provider     Provider
	ProviderName string
	Model        string
}
type AIStatus struct {
	Provider          string `json:"provider"`
	Configured        bool   `json:"configured"`
	Model             string `json:"model,omitempty"`
	ConfigurationOnly bool   `json:"configuration_only"`
}

func (s *AIService) Status() AIStatus {
	provider := ""
	if s != nil {
		provider = s.ProviderName
	}
	status := AIStatus{Provider: provider, Configured: s != nil && s.Provider != nil, ConfigurationOnly: true}
	if status.Configured {
		status.Model = s.Model
	}
	return status
}

// Check sends a fixed, non-financial probe, never user input or a database operation.
func (s *AIService) Check(ctx context.Context) error {
	if s == nil || s.Provider == nil {
		return ErrAIConfiguration
	}
	response, err := s.Provider.ChatCompletion(ctx, ChatRequest{Messages: []Message{{Role: "user", Content: `Return only the JSON object {"ok":true}. Do not add commentary or Markdown.`}}, MaxTokens: 64})
	if err != nil {
		return err
	}
	if response == nil {
		return ErrAIInvalidResponse
	}
	var result struct {
		OK bool `json:"ok"`
	}
	decoder := json.NewDecoder(strings.NewReader(response.Content))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&result) != nil || !result.OK || !json.Valid([]byte(response.Content)) {
		return ErrAIInvalidResponse
	}
	return nil
}
