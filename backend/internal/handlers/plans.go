package handlers

import (
	"errors"
	"github.com/labstack/echo/v4"
	"myexpense/backend/internal/models"
)

func (h *AuthHandler) planFailure(c echo.Context, err error) error {
	if errors.Is(err, models.ErrPlanNotFound) {
		return c.JSON(404, Response{Message: "Plan not found."})
	}
	if errors.Is(err, models.ErrPlanConflict) {
		return c.JSON(409, Response{Message: "A budget already exists for this category, currency, and month, or the account has reached 500 plans."})
	}
	return h.expenseFailure(c, err)
}
func (h *AuthHandler) plansList(c echo.Context, kind string) error {
	p, err := h.Plans.List(c.Request().Context(), c.Get("auth").(models.AccessSession).UserID, kind)
	if err != nil {
		return h.planFailure(c, err)
	}
	return c.JSON(200, Response{Success: true, Data: p})
}
func (h *AuthHandler) plansGet(c echo.Context, kind string) error {
	p, err := h.Plans.Get(c.Request().Context(), c.Get("auth").(models.AccessSession).UserID, kind, c.Param("id"))
	if err != nil {
		return h.planFailure(c, err)
	}
	return c.JSON(200, Response{Success: true, Data: p})
}
func (h *AuthHandler) plansSave(c echo.Context, kind string) error {
	p, err := decodeJSON[models.PlanPatch](c)
	if err != nil {
		return h.planFailure(c, err)
	}
	result, err := h.Plans.Save(c.Request().Context(), c.Get("auth").(models.AccessSession).UserID, kind, c.Param("id"), p)
	if err != nil {
		return h.planFailure(c, err)
	}
	status := 200
	if c.Param("id") == "" {
		status = 201
	}
	return c.JSON(status, Response{Success: true, Data: result})
}
func (h *AuthHandler) plansDelete(c echo.Context, kind string) error {
	err := h.Plans.Delete(c.Request().Context(), c.Get("auth").(models.AccessSession).UserID, kind, c.Param("id"))
	if err != nil {
		return h.planFailure(c, err)
	}
	return c.JSON(200, Response{Success: true, Message: "Plan deleted. Existing expenses are preserved."})
}
