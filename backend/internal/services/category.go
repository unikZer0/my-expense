package services

import (
	"context"
	"myexpense/backend/internal/models"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

type CategoryRepository interface {
	List(context.Context, string) ([]models.Category, error)
	Get(context.Context, string, string) (models.Category, error)
	Save(context.Context, string, string, models.CategoryPatch) (models.Category, error)
	Delete(context.Context, string, string) error
}
type CategoryService struct{ Repo CategoryRepository }

var categoryUUID = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
var categoryColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
var categoryIcon = regexp.MustCompile(`^[a-z][a-z0-9-]{0,39}$`)

func (s *CategoryService) List(ctx context.Context, owner string) ([]models.Category, error) {
	if owner == "" {
		return nil, models.ErrUnauthorized
	}
	return s.Repo.List(ctx, owner)
}
func (s *CategoryService) Get(ctx context.Context, owner, id string) (models.Category, error) {
	id = strings.ToLower(id)
	if owner == "" {
		return models.Category{}, models.ErrUnauthorized
	}
	if !categoryUUID.MatchString(id) {
		return models.Category{}, models.ErrCategoryNotFound
	}
	return s.Repo.Get(ctx, owner, id)
}
func (s *CategoryService) Save(ctx context.Context, owner, id string, p models.CategoryPatch) (models.Category, error) {
	id = strings.ToLower(id)
	if owner == "" {
		return models.Category{}, models.ErrUnauthorized
	}
	if id != "" && !categoryUUID.MatchString(id) {
		return models.Category{}, models.ErrCategoryNotFound
	}
	fields := []models.FieldError{}
	add := func(field, code, message string) {
		fields = append(fields, models.FieldError{Field: field, Code: code, Message: message})
	}
	if id == "" && p.Name == nil {
		add("name", "REQUIRED_NAME", "Enter a category name.")
	}
	if id != "" && p.Name == nil && p.Icon == nil && p.Color == nil && !p.ParentID.Set {
		add("category", "EMPTY_PATCH", "Provide at least one category field to update.")
	}
	if p.Name != nil {
		v := strings.TrimSpace(*p.Name)
		p.Name = &v
		if v == "" || utf8.RuneCountInString(v) > 50 || strings.ContainsFunc(v, unicode.IsControl) {
			add("name", "INVALID_NAME", "Category names must contain 1–50 characters without control characters.")
		}
	}
	if p.Icon != nil {
		v := strings.TrimSpace(*p.Icon)
		p.Icon = &v
		if !categoryIcon.MatchString(v) {
			add("icon", "INVALID_ICON", "Use an icon name with lowercase letters, numbers, and hyphens, up to 40 characters.")
		}
	}
	if p.Color != nil {
		v := strings.TrimSpace(*p.Color)
		p.Color = &v
		if !categoryColor.MatchString(v) {
			add("color", "INVALID_COLOR", "Use a six-digit hex colour, such as #688261.")
		}
	}
	if p.ParentID.Value != nil {
		v := strings.ToLower(strings.TrimSpace(*p.ParentID.Value))
		p.ParentID.Value = &v
		if !categoryUUID.MatchString(v) {
			add("parent_id", "INVALID_PARENT", "Choose an existing parent category or no parent.")
		}
	}
	if len(fields) > 0 {
		return models.Category{}, &models.ValidationError{Fields: fields}
	}
	return s.Repo.Save(ctx, owner, id, p)
}
func (s *CategoryService) Delete(ctx context.Context, owner, id string) error {
	id = strings.ToLower(id)
	if owner == "" {
		return models.ErrUnauthorized
	}
	if !categoryUUID.MatchString(id) {
		return models.ErrCategoryNotFound
	}
	return s.Repo.Delete(ctx, owner, id)
}
