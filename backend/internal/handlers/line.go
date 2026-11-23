package handlers

import (
	"errors"
	"github.com/labstack/echo/v4"
	"io"
	"myexpense/backend/internal/models"
	"net/url"
	"regexp"
)

var platformUUID = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

func (h *AuthHandler) lineFailure(c echo.Context, err error) error {
	var validation *models.ValidationError
	var httpError *echo.HTTPError
	if errors.As(err, &validation) || errors.Is(err, models.ErrUnauthorized) {
		return h.userFailure(c, err)
	}
	if errors.As(err, &httpError) {
		return err
	}
	status, code, message := 503, "LINE_UNAVAILABLE", "LINE Messaging is temporarily unavailable. Please try again."
	switch {
	case errors.Is(err, models.ErrLineUnavailable):
		code, message = "LINE_NOT_CONFIGURED", "LINE Messaging is not configured yet."
	case errors.Is(err, models.ErrLineCode):
		status, code, message = 410, "LINE_CODE_EXPIRED", "This linking code is invalid or expired. Generate a new code."
	case errors.Is(err, models.ErrLineConflict):
		status, code, message = 409, "LINE_ALREADY_LINKED", "Disconnect the existing LINE bot connection before linking another account."
	case errors.Is(err, models.ErrLineNotLinked):
		status, code, message = 404, "LINE_NOT_LINKED", "LINE bot connection not found."
	}
	return c.JSON(status, Response{Message: message, Errors: []models.FieldError{{Code: code, Message: message}}})
}
func (h *AuthHandler) platformAccounts(c echo.Context) error {
	accounts, err := h.Line.Repo.Accounts(c.Request().Context(), c.Get("auth").(models.AccessSession).UserID)
	if err != nil {
		return h.lineFailure(c, err)
	}
	return c.JSON(200, Response{Success: true, Message: "Messaging accounts", Data: accounts})
}
func (h *AuthHandler) lineStatus(c echo.Context) error {
	friendURL := ""
	if h.Line.BasicID != "" {
		friendURL = "https://line.me/R/ti/p/" + url.PathEscape(h.Line.BasicID)
	}
	return c.JSON(200, Response{Success: true, Data: map[string]any{"configured": h.Line.Enabled, "add_friend_url": friendURL}})
}
func (h *AuthHandler) lineLinkCode(c echo.Context) error {
	input, err := decodeJSON[struct {
		Platform string `json:"platform"`
	}](c)
	if err != nil {
		return h.lineFailure(c, err)
	}
	if input.Platform != "line" {
		return h.lineFailure(c, &models.ValidationError{Fields: []models.FieldError{{Field: "platform", Code: "INVALID_PLATFORM", Message: "Choose the LINE messaging platform."}}})
	}
	code, err := h.Line.GenerateCode(c.Request().Context(), c.Get("auth").(models.AccessSession).UserID)
	if err != nil {
		return h.lineFailure(c, err)
	}
	return c.JSON(201, Response{Success: true, Message: "Send this code to the bot in a private chat", Data: code})
}
func (h *AuthHandler) lineLinkComplete(c echo.Context) error {
	input, err := decodeJSON[struct {
		Platform string `json:"platform"`
		Code     string `json:"link_code"`
	}](c)
	if err != nil {
		return h.lineFailure(c, err)
	}
	if input.Platform != "line" {
		return h.lineFailure(c, &models.ValidationError{Fields: []models.FieldError{{Field: "platform", Code: "INVALID_PLATFORM", Message: "Choose the LINE messaging platform."}}})
	}
	account, err := h.Line.LinkStatus(c.Request().Context(), c.Get("auth").(models.AccessSession).UserID, input.Code)
	if err != nil {
		return h.lineFailure(c, err)
	}
	status := 202
	if account != nil {
		status = 200
	}
	return c.JSON(status, Response{Success: true, Message: "Link verification status", Data: map[string]any{"linked": account != nil, "account": account}})
}
func (h *AuthHandler) lineUnlink(c echo.Context) error {
	if !platformUUID.MatchString(c.Param("id")) {
		return h.lineFailure(c, models.ErrLineNotLinked)
	}
	if err := h.Line.Repo.Unlink(c.Request().Context(), c.Get("auth").(models.AccessSession).UserID, c.Param("id")); err != nil {
		return h.lineFailure(c, err)
	}
	return c.JSON(200, Response{Success: true, Message: "LINE bot disconnected. Existing expenses are unchanged."})
}
func (h *AuthHandler) lineWebhook(c echo.Context) error {
	body, err := io.ReadAll(io.LimitReader(c.Request().Body, (1<<20)+1))
	if err != nil {
		return echo.NewHTTPError(400)
	}
	if len(body) > 1<<20 {
		return echo.NewHTTPError(413)
	}
	err = h.Line.Receive(c.Request().Context(), body, c.Request().Header.Get("X-Line-Signature"))
	if errors.Is(err, models.ErrUnauthorized) {
		return c.JSON(401, Response{Message: "Invalid LINE webhook signature"})
	}
	if err != nil {
		return h.lineFailure(c, err)
	}
	return c.JSON(200, Response{Success: true, Message: "Webhook accepted"})
}
