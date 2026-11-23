package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"

	"github.com/labstack/echo/v4"
	"myexpense/backend/internal/models"
)

// decodeJSON rejects unknown/read-only fields and trailing JSON values.
func decodeJSON[T any](c echo.Context) (T, error) {
	var input T
	mediaType, _, err := mime.ParseMediaType(c.Request().Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		return input, echo.NewHTTPError(http.StatusUnsupportedMediaType)
	}
	decoder := json.NewDecoder(c.Request().Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		return input, &models.ValidationError{Fields: []models.FieldError{{Field: "body", Code: "INVALID_JSON", Message: "Send a JSON object containing only the supported fields."}}}
	}
	if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
		return input, &models.ValidationError{Fields: []models.FieldError{{Field: "body", Code: "INVALID_JSON", Message: "Send exactly one JSON object."}}}
	}
	return input, nil
}

func (h *AuthHandler) userFailure(c echo.Context, err error) error {
	var validation *models.ValidationError
	if errors.As(err, &validation) {
		return c.JSON(http.StatusBadRequest, Response{Success: false, Message: "Validation failed", Errors: validation.Fields})
	}
	var httpError *echo.HTTPError
	if errors.As(err, &httpError) {
		return err
	}
	if errors.Is(err, models.ErrUnauthorized) {
		return h.failure(c, err)
	}
	return c.JSON(http.StatusServiceUnavailable, Response{Success: false, Message: "Account service is temporarily unavailable. Please try again.", Errors: []models.FieldError{{Code: "ACCOUNT_UNAVAILABLE", Message: "Your changes could not be completed. Please try again."}}})
}
func (h *AuthHandler) updateProfile(c echo.Context) error {
	patch, err := decodeJSON[models.ProfilePatch](c)
	if err != nil {
		return h.userFailure(c, err)
	}
	user, err := h.Users.UpdateProfile(c.Request().Context(), c.Get("auth").(models.AccessSession).UserID, patch)
	if err != nil {
		return h.userFailure(c, err)
	}
	return c.JSON(http.StatusOK, Response{Success: true, Message: "Profile updated", Data: user})
}
func (h *AuthHandler) requestDeletion(c echo.Context) error {
	input, err := decodeJSON[struct {
		Confirmation string `json:"confirmation"`
	}](c)
	if err != nil {
		return h.userFailure(c, err)
	}
	request, err := h.Users.RequestDeletion(c.Request().Context(), c.Get("auth").(models.AccessSession).UserID, input.Confirmation)
	if err != nil {
		return h.userFailure(c, err)
	}
	h.clearRefresh(c)
	return c.JSON(http.StatusAccepted, Response{Success: true, Message: "Account deletion requested. You have been signed out of all sessions.", Data: request})
}
