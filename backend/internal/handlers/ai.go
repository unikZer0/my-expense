package handlers

import (
	"context"
	"errors"
	"github.com/labstack/echo/v4"
	"myexpense/backend/internal/models"
	"myexpense/backend/internal/services"
)

func (h *AuthHandler) aiStatus(c echo.Context) error {
	return c.JSON(200, Response{Success: true, Message: "AI configuration status; no provider request was made", Data: h.AI.Status()})
}
func (h *AuthHandler) aiCheck(c echo.Context) error {
	if err := h.AI.Check(c.Request().Context()); err != nil {
		return h.aiFailure(c, err)
	}
	status := h.AI.Status()
	return c.JSON(200, Response{Success: true, Message: "AI provider connection verified", Data: map[string]any{"provider": status.Provider, "connected": true}})
}
func (h *AuthHandler) aiFailure(c echo.Context, err error) error {
	var validation *models.ValidationError
	var httpError *echo.HTTPError
	if errors.As(err, &validation) || errors.Is(err, models.ErrUnauthorized) {
		return h.userFailure(c, err)
	}
	if errors.As(err, &httpError) {
		return err
	}
	status, code, message := 503, "AI_UNAVAILABLE", "AI provider is temporarily unavailable. Please try again."
	switch {
	case errors.Is(err, models.ErrAIDraftCancelled):
		status, code, message = 410, "AI_DRAFT_CANCELLED", "This AI draft was cancelled. Parse your message again."
	case errors.Is(err, models.ErrLineNotLinked):
		status, code, message = 403, "LINE_NOT_LINKED", "LINE bot connection not found."
	case errors.Is(err, models.ErrAIDraftNotFound):
		status, code, message = 404, "AI_DRAFT_NOT_FOUND", "This AI draft is not available. Parse your message again."
	case errors.Is(err, models.ErrAIDraftExpired):
		status, code, message = 410, "AI_DRAFT_EXPIRED", "This AI draft has expired. Parse your message again."
	case errors.Is(err, models.ErrAIDraftConfirmed):
		status, code, message = 409, "AI_DRAFT_CONFIRMED", "This AI draft was already confirmed. Refresh your expenses."
	case errors.Is(err, models.ErrExpenseCategory):
		status, code, message = 400, "INVALID_CATEGORY", "Choose an available category."
	case errors.Is(err, services.ErrAIConfiguration):
		code, message = "AI_CONFIGURATION_ERROR", "AI provider credentials or model configuration are unavailable or invalid."
	case errors.Is(err, services.ErrAITimeout):
		status, code, message = 504, "AI_TIMEOUT", "AI request timed out. Please try again."
	case errors.Is(err, services.ErrAIRateLimited):
		status, code, message = 429, "AI_RATE_LIMITED", "AI provider rate limit reached. Please try again later."
	case errors.Is(err, services.ErrAIInvalidResponse):
		status, code, message = 502, "AI_INVALID_RESPONSE", "AI provider returned an invalid response."
	case errors.Is(err, context.Canceled):
		status, code, message = 408, "AI_CANCELLED", "AI request was cancelled."
	}
	return c.JSON(status, Response{Success: false, Message: message, Errors: []models.FieldError{{Code: code, Message: message}}})
}

func (h *AuthHandler) aiGetDraft(c echo.Context) error {
	draft, err := h.AIParser.GetDraft(c.Request().Context(), c.Get("auth").(models.AccessSession).UserID, c.Param("id"))
	if err != nil {
		return h.aiFailure(c, err)
	}
	return c.JSON(200, Response{Success: true, Message: "Review the existing AI draft", Data: draft})
}

func (h *AuthHandler) aiParse(c echo.Context) error {
	input, err := decodeJSON[struct {
		Message string `json:"message"`
		Source  string `json:"source"`
	}](c)
	if err != nil {
		return h.aiFailure(c, err)
	}
	if input.Source != "" && input.Source != "web" {
		return h.aiFailure(c, &models.ValidationError{Fields: []models.FieldError{{Field: "source", Code: "INVALID_SOURCE", Message: "Source must be web or omitted."}}})
	}
	draft, err := h.AIParser.Parse(c.Request().Context(), c.Get("auth").(models.AccessSession).UserID, input.Message)
	if err != nil {
		return h.aiFailure(c, err)
	}
	return c.JSON(200, Response{Success: true, Message: "Review this draft before confirming. No expenses have been saved.", Data: draft})
}
func (h *AuthHandler) aiConfirm(c echo.Context) error {
	input, err := decodeJSON[models.AIConfirmRequest](c)
	if err != nil {
		return h.aiFailure(c, err)
	}
	expenses, err := h.AIParser.Confirm(c.Request().Context(), c.Get("auth").(models.AccessSession).UserID, input)
	if err != nil {
		return h.aiFailure(c, err)
	}
	return c.JSON(201, Response{Success: true, Message: "Reviewed expenses saved", Data: map[string]any{"expenses": expenses}})
}
