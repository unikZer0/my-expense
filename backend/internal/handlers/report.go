package handlers

import (
	"errors"
	"github.com/labstack/echo/v4"
	"myexpense/backend/internal/models"
	"net/url"
)

func (h *AuthHandler) report(c echo.Context, period string) error {
	params, err := url.ParseQuery(c.Request().URL.RawQuery)
	if err != nil {
		return h.userFailure(c, &models.ValidationError{Fields: []models.FieldError{{Field: "query", Code: "INVALID_QUERY", Message: "Use only supported report filters."}}})
	}
	q := map[string]string{}
	for key, values := range params {
		if len(values) != 1 {
			return h.userFailure(c, &models.ValidationError{Fields: []models.FieldError{{Field: key, Code: "DUPLICATE_FILTER", Message: "Provide each report filter only once."}}})
		}
		q[key] = values[0]
	}
	report, err := h.Reports.Get(c.Request().Context(), c.Get("auth").(models.AccessSession).UserID, period, q)
	if err != nil {
		if errors.Is(err, models.ErrExchangeUnavailable) {
			return c.JSON(503, Response{Success: false, Message: "Historical exchange rates are unavailable for some expense dates. Turn off conversion to view original amounts."})
		}
		var validation *models.ValidationError
		if errors.As(err, &validation) || errors.Is(err, models.ErrUnauthorized) {
			return h.userFailure(c, err)
		}
		return c.JSON(503, Response{Success: false, Message: "Reports are temporarily unavailable. Please try again.", Errors: []models.FieldError{{Code: "REPORTS_UNAVAILABLE", Message: "Reports are temporarily unavailable. Please try again."}}})
	}
	return c.JSON(200, Response{Success: true, Message: "Saved expense report", Data: report})
}
