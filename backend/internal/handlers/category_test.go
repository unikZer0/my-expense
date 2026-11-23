package handlers

import (
	"context"
	"errors"
	"myexpense/backend/internal/models"
	"myexpense/backend/internal/services"
	"net/http/httptest"
	"strings"
	"testing"
)

type categoryHandlerRepo struct {
	called bool
	owner  string
	err    error
	parent models.NullableCategoryParent
}

func (r *categoryHandlerRepo) List(_ context.Context, owner string) ([]models.Category, error) {
	r.called = true
	r.owner = owner
	return []models.Category{}, r.err
}
func (r *categoryHandlerRepo) Get(ctx context.Context, owner, id string) (models.Category, error) {
	r.List(ctx, owner)
	return models.Category{ID: id}, r.err
}
func (r *categoryHandlerRepo) Save(ctx context.Context, owner, id string, p models.CategoryPatch) (models.Category, error) {
	r.parent = p.ParentID
	return r.Get(ctx, owner, id)
}
func (r *categoryHandlerRepo) Delete(ctx context.Context, owner, id string) error {
	r.List(ctx, owner)
	return r.err
}
func TestCategoryEndpoints(t *testing.T) {
	const id = "12345678-1234-1234-1234-123456789abc"
	for _, test := range []struct {
		name, method, path, body, token, origin string
		err                                     error
		status                                  int
		called                                  bool
	}{
		{"list", "GET", "", "", "valid-token", "", nil, 200, true},
		{"anonymous", "GET", "", "", "", "", nil, 401, false},
		{"get", "GET", "/" + id, "", "valid-token", "", nil, 200, true},
		{"create", "POST", "", `{"name":"Food trip","parent_id":null}`, "valid-token", "http://localhost:8080", nil, 201, true},
		{"patch", "PATCH", "/" + id, `{"parent_id":null}`, "valid-token", "http://localhost:8080", nil, 200, true},
		{"delete", "DELETE", "/" + id, "", "valid-token", "http://localhost:8080", nil, 200, true},
		{"origin", "POST", "", `{"name":"New"}`, "valid-token", "https://attacker.example", nil, 403, false},
		{"foreign owner input", "POST", "", `{"name":"New","user_id":"foreign"}`, "valid-token", "http://localhost:8080", nil, 400, false},
		{"system input", "POST", "", `{"name":"New","system":true}`, "valid-token", "http://localhost:8080", nil, 400, false},
		{"empty", "PATCH", "/" + id, `{}`, "valid-token", "http://localhost:8080", nil, 400, false},
		{"null body", "POST", "", `null`, "valid-token", "http://localhost:8080", nil, 400, false},
		{"trailing body", "POST", "", `{"name":"New"}{}`, "valid-token", "http://localhost:8080", nil, 400, false},
		{"invalid color", "POST", "", `{"name":"New","color":"red"}`, "valid-token", "http://localhost:8080", nil, 400, false},
		{"invalid icon", "POST", "", `{"name":"New","icon":"<svg>"}`, "valid-token", "http://localhost:8080", nil, 400, false},
		{"invalid parent", "POST", "", `{"name":"New","parent_id":123}`, "valid-token", "http://localhost:8080", nil, 400, false},
		{"invalid id", "GET", "/bad", "", "valid-token", "", nil, 404, false},
		{"read only", "DELETE", "/" + id, "", "valid-token", "http://localhost:8080", models.ErrCategoryReadOnly, 403, true},
		{"in use", "DELETE", "/" + id, "", "valid-token", "http://localhost:8080", models.ErrCategoryInUse, 409, true},
		{"missing", "GET", "/" + id, "", "valid-token", "", models.ErrCategoryNotFound, 404, true},
		{"duplicate", "POST", "", `{"name":"New"}`, "valid-token", "http://localhost:8080", models.ErrCategoryDuplicate, 409, true},
		{"cycle", "PATCH", "/" + id, `{"parent_id":"` + id + `"}`, "valid-token", "http://localhost:8080", models.ErrCategoryCycle, 409, true},
		{"internal", "GET", "", "", "valid-token", "", errors.New("private database details"), 503, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			repo := &categoryHandlerRepo{err: test.err}
			e := New("test", "http://localhost:8080")
			(&AuthHandler{Service: &services.AuthService{Repo: &userHandlerAuthRepo{}, Store: &userHandlerStore{}}, Categories: &services.CategoryService{Repo: repo}, FrontendURL: "http://localhost:8080"}).Register(e)
			req := httptest.NewRequest(test.method, "/api/v1/categories"+test.path, strings.NewReader(test.body))
			req.Header.Set("Origin", test.origin)
			req.Header.Set("Content-Type", "application/json")
			if test.token != "" {
				req.Header.Set("Authorization", "Bearer "+test.token)
			}
			response := httptest.NewRecorder()
			e.ServeHTTP(response, req)
			if response.Code != test.status || repo.called != test.called {
				t.Fatalf("%d %s", response.Code, response.Body.String())
			}
			if repo.called && repo.owner != "current-user" {
				t.Fatal("wrong category owner")
			}
			if strings.Contains(response.Body.String(), "private database details") {
				t.Fatal("leaked error")
			}
			if test.name == "patch" && (!repo.parent.Set || repo.parent.Value != nil) {
				t.Fatal("null parent was not preserved")
			}
		})
	}
}
