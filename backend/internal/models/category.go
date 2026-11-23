package models

import (
	"encoding/json"
	"errors"
	"time"
)

var (
	ErrCategoryNotFound  = errors.New("category not found")
	ErrCategoryReadOnly  = errors.New("default categories are read-only")
	ErrCategoryInUse     = errors.New("category is referenced")
	ErrCategoryDuplicate = errors.New("category name already exists")
	ErrCategoryParent    = errors.New("invalid category parent")
	ErrCategoryCycle     = errors.New("circular category relationship")
)

type Category struct {
	ID        string    `json:"id"`
	ParentID  *string   `json:"parent_id"`
	Name      string    `json:"name"`
	Icon      string    `json:"icon"`
	Color     string    `json:"color"`
	System    bool      `json:"system"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// NullableCategoryParent distinguishes an omitted parent from an explicit null (move to root).
type NullableCategoryParent struct {
	Set   bool
	Value *string
}

func (p *NullableCategoryParent) UnmarshalJSON(data []byte) error {
	p.Set = true
	return json.Unmarshal(data, &p.Value)
}

type CategoryPatch struct {
	Name     *string                `json:"name"`
	ParentID NullableCategoryParent `json:"parent_id"`
	Icon     *string                `json:"icon"`
	Color    *string                `json:"color"`
}
