package handlers

import (
	"errors"
	"github.com/labstack/echo/v4"
	"myexpense/backend/internal/models"
	"net/url"
)

func (h *AuthHandler) incomeFailure(c echo.Context, err error) error {
	if errors.Is(err, models.ErrIncomeNotFound) {
		return c.JSON(404, Response{Message: "Income not found."})
	}
	var validation *models.ValidationError
	var httpError *echo.HTTPError
	if errors.As(err, &validation) || errors.As(err, &httpError) || errors.Is(err, models.ErrUnauthorized) {
		return h.expenseFailure(c, err)
	}
	return c.JSON(503, Response{Message: "Income is temporarily unavailable. Please try again."})
}
func (h *AuthHandler) incomeList(c echo.Context) error {
	values, err := url.ParseQuery(c.Request().URL.RawQuery)
	if err != nil {
		return h.incomeFailure(c, &models.ValidationError{Fields: []models.FieldError{{Field: "query", Code: "INVALID_FILTER", Message: "Use only supported income filters."}}})
	}
	filters := map[string]string{}
	for key, entry := range values {
		if len(entry) != 1 {
			return h.incomeFailure(c, &models.ValidationError{Fields: []models.FieldError{{Field: key, Code: "DUPLICATE_FILTER", Message: "Provide each income filter only once."}}})
		}
		filters[key] = entry[0]
	}
	result, err := h.Income.List(c.Request().Context(), c.Get("auth").(models.AccessSession).UserID, filters)
	if err != nil {
		return h.incomeFailure(c, err)
	}
	return c.JSON(200, Response{Success: true, Data: result})
}
func (h *AuthHandler) incomeGet(c echo.Context) error {
	result, err := h.Income.Get(c.Request().Context(), c.Get("auth").(models.AccessSession).UserID, c.Param("id"))
	if err != nil {
		return h.incomeFailure(c, err)
	}
	return c.JSON(200, Response{Success: true, Data: result})
}
func (h *AuthHandler) incomeSave(c echo.Context) error {
	patch, err := decodeJSON[models.IncomePatch](c)
	if err != nil {
		return h.incomeFailure(c, err)
	}
	result, err := h.Income.Save(c.Request().Context(), c.Get("auth").(models.AccessSession).UserID, c.Param("id"), patch)
	if err != nil {
		return h.incomeFailure(c, err)
	}
	status := 200
	if c.Param("id") == "" {
		status = 201
	}
	return c.JSON(status, Response{Success: true, Data: result})
}
func (h *AuthHandler) incomeDelete(c echo.Context) error {
	if err := h.Income.Delete(c.Request().Context(), c.Get("auth").(models.AccessSession).UserID, c.Param("id")); err != nil {
		return h.incomeFailure(c, err)
	}
	return c.JSON(200, Response{Success: true, Message: "Income deleted from your account."})
}
