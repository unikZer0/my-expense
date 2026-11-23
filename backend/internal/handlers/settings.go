package handlers

import (
	"github.com/labstack/echo/v4"
	"myexpense/backend/internal/models"
	"net/http"
)

func (h *AuthHandler) getSettings(c echo.Context) error {
	settings, err := h.Settings.Get(c.Request().Context(), c.Get("auth").(models.AccessSession).UserID)
	if err != nil {
		return h.userFailure(c, err)
	}
	return c.JSON(http.StatusOK, Response{Success: true, Message: "Current settings", Data: settings})
}
func (h *AuthHandler) updateSettings(c echo.Context) error {
	patch, err := decodeJSON[models.SettingsPatch](c)
	if err != nil {
		return h.userFailure(c, err)
	}
	settings, err := h.Settings.Update(c.Request().Context(), c.Get("auth").(models.AccessSession).UserID, patch)
	if err != nil {
		return h.userFailure(c, err)
	}
	return c.JSON(http.StatusOK, Response{Success: true, Message: "Settings saved. Historical transactions are unchanged.", Data: settings})
}
