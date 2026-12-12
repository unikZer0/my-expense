package handlers

import (
	"errors"
	"github.com/labstack/echo/v4"
	"myexpense/backend/internal/models"
	"net/http"
	"net/url"
)

func (h *AuthHandler) expenseFailure(c echo.Context, err error) error {
	var validation *models.ValidationError
	var httpError *echo.HTTPError
	if errors.As(err, &validation) || errors.Is(err, models.ErrUnauthorized) {
		return h.userFailure(c, err)
	}
	if errors.As(err, &httpError) {
		return err
	}
	status, code, message := 503, "EXPENSES_UNAVAILABLE", "Expenses are temporarily unavailable. Please try again."
	if errors.Is(err, models.ErrExpenseNotFound) {
		status, code, message = 404, "EXPENSE_NOT_FOUND", "Expense not found."
	}
	if errors.Is(err, models.ErrExpenseCategory) {
		status, code, message = 400, "INVALID_CATEGORY", "Choose an available category."
	}
	return c.JSON(status, Response{Success: false, Message: message, Errors: []models.FieldError{{Code: code, Message: message}}})
}
func (h *AuthHandler) listExpenses(c echo.Context) error {
	params, parseErr := url.ParseQuery(c.Request().URL.RawQuery)
	if parseErr != nil {
		return h.expenseFailure(c, &models.ValidationError{Fields: []models.FieldError{{Field: "query", Code: "INVALID_QUERY", Message: "Use only supported expense filters."}}})
	}
	q := map[string]string{}
	for key, values := range params {
		if len(values) != 1 {
			return h.expenseFailure(c, &models.ValidationError{Fields: []models.FieldError{{Field: key, Code: "DUPLICATE_FILTER", Message: "Provide each expense filter only once."}}})
		}
		q[key] = values[0]
	}
	data, err := h.Expenses.List(c.Request().Context(), c.Get("auth").(models.AccessSession).UserID, q)
	if err != nil {
		return h.expenseFailure(c, err)
	}
	return c.JSON(200, Response{Success: true, Message: "Expenses", Data: data})
}
func (h *AuthHandler) getExpense(c echo.Context) error {
	data, err := h.Expenses.Get(c.Request().Context(), c.Get("auth").(models.AccessSession).UserID, c.Param("id"))
	if err != nil {
		return h.expenseFailure(c, err)
	}
	return c.JSON(200, Response{Success: true, Message: "Expense", Data: data})
}
func (h *AuthHandler) saveExpense(c echo.Context) error {
	p, err := decodeJSON[models.ExpensePatch](c)
	if err != nil {
		return h.expenseFailure(c, err)
	}
	data, err := h.Expenses.Save(c.Request().Context(), c.Get("auth").(models.AccessSession).UserID, c.Param("id"), p)
	if err != nil {
		return h.expenseFailure(c, err)
	}
	status := 200
	if c.Request().Method == http.MethodPost {
		status = 201
		c.Response().Header().Set("Location", "/api/v1/expenses/"+data.ID)
	}
	return c.JSON(status, Response{Success: true, Message: "Expense saved", Data: data})
}
func (h *AuthHandler) deleteExpense(c echo.Context) error {
	if err := h.Expenses.Delete(c.Request().Context(), c.Get("auth").(models.AccessSession).UserID, c.Param("id")); err != nil {
		return h.expenseFailure(c, err)
	}
	return c.JSON(200, Response{Success: true, Message: "Expense deleted"})
}

func (h *AuthHandler) deleteExpenses(c echo.Context) error {
	input, err := decodeJSON[models.ExpenseBulkDeleteRequest](c)
	if err != nil {
		return h.expenseFailure(c, err)
	}
	deleted, err := h.Expenses.DeleteMany(c.Request().Context(), c.Get("auth").(models.AccessSession).UserID, input.IDs)
	if err != nil {
		return h.expenseFailure(c, err)
	}
	return c.JSON(200, Response{Success: true, Message: "Expenses deleted", Data: models.ExpenseBulkDeleteResult{Deleted: deleted}})
}
