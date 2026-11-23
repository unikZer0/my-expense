package handlers

import (
	"errors"
	"github.com/labstack/echo/v4"
	"myexpense/backend/internal/models"
	"net/http"
)

func (h *AuthHandler) categoryFailure(c echo.Context, err error) error {
	var validation *models.ValidationError
	if errors.As(err, &validation) || errors.Is(err, models.ErrUnauthorized) {
		return h.userFailure(c, err)
	}
	var httpErr *echo.HTTPError
	if errors.As(err, &httpErr) {
		return err
	}
	status, code, message := http.StatusServiceUnavailable, "CATEGORIES_UNAVAILABLE", "Categories are temporarily unavailable. Please try again."
	switch {
	case errors.Is(err, models.ErrCategoryNotFound):
		status, code, message = 404, "CATEGORY_NOT_FOUND", "Category not found."
	case errors.Is(err, models.ErrCategoryReadOnly):
		status, code, message = 403, "CATEGORY_READ_ONLY", "Default categories are read-only."
	case errors.Is(err, models.ErrCategoryInUse):
		status, code, message = 409, "CATEGORY_IN_USE", "Reassign linked expenses and child categories before deleting this category."
	case errors.Is(err, models.ErrCategoryDuplicate):
		status, code, message = 409, "CATEGORY_DUPLICATE", "Choose a unique category name."
	case errors.Is(err, models.ErrCategoryParent):
		status, code, message = 400, "INVALID_PARENT", "Choose an existing parent category or no parent."
	case errors.Is(err, models.ErrCategoryCycle):
		status, code, message = 409, "CATEGORY_CYCLE", "A category cannot be its own descendant."
	}
	return c.JSON(status, Response{Success: false, Message: message, Errors: []models.FieldError{{Code: code, Message: message}}})
}
func (h *AuthHandler) listCategories(c echo.Context) error {
	data, err := h.Categories.List(c.Request().Context(), c.Get("auth").(models.AccessSession).UserID)
	if err != nil {
		return h.categoryFailure(c, err)
	}
	return c.JSON(200, Response{Success: true, Message: "Categories", Data: data})
}
func (h *AuthHandler) getCategory(c echo.Context) error {
	data, err := h.Categories.Get(c.Request().Context(), c.Get("auth").(models.AccessSession).UserID, c.Param("id"))
	if err != nil {
		return h.categoryFailure(c, err)
	}
	return c.JSON(200, Response{Success: true, Message: "Category", Data: data})
}
func (h *AuthHandler) saveCategory(c echo.Context) error {
	p, err := decodeJSON[models.CategoryPatch](c)
	if err != nil {
		return h.categoryFailure(c, err)
	}
	data, err := h.Categories.Save(c.Request().Context(), c.Get("auth").(models.AccessSession).UserID, c.Param("id"), p)
	if err != nil {
		return h.categoryFailure(c, err)
	}
	status := 200
	if c.Request().Method == http.MethodPost {
		status = 201
		c.Response().Header().Set("Location", "/api/v1/categories/"+data.ID)
	}
	return c.JSON(status, Response{Success: true, Message: "Category saved", Data: data})
}
func (h *AuthHandler) deleteCategory(c echo.Context) error {
	if err := h.Categories.Delete(c.Request().Context(), c.Get("auth").(models.AccessSession).UserID, c.Param("id")); err != nil {
		return h.categoryFailure(c, err)
	}
	return c.JSON(200, Response{Success: true, Message: "Category deleted"})
}
