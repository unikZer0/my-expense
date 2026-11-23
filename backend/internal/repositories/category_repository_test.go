package repositories

import (
	"context"
	"errors"
	"myexpense/backend/internal/models"
	"myexpense/backend/internal/services"
	"strings"
	"sync"
	"testing"
)

func TestIntegrationCategoryOwnershipHierarchyAndDeletion(t *testing.T) {
	auth := integrationRepository(t)
	ctx := context.Background()
	owner, err := auth.ResolveIdentity(ctx, models.Identity{Provider: "google", Subject: "category-owner", Name: "Owner"}, "")
	if err != nil {
		t.Fatal(err)
	}
	other, err := auth.ResolveIdentity(ctx, models.Identity{Provider: "line", Subject: "category-other", Name: "Other"}, "")
	if err != nil {
		t.Fatal(err)
	}
	repo := &CategoryRepository{Pool: auth.Pool}
	service := &services.CategoryService{Repo: repo}
	defaults, err := service.List(ctx, owner.ID)
	if err != nil || len(defaults) != 5 {
		t.Fatalf("defaults: %v %v", defaults, err)
	}
	create := func(user, name string, parent *string) models.Category {
		t.Helper()
		c, err := service.Save(ctx, user, "", models.CategoryPatch{Name: &name, ParentID: models.NullableCategoryParent{Set: true, Value: parent}})
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	root := create(owner.ID, "Travel", nil)
	child := create(owner.ID, "Flights", &root.ID)
	grandchild := create(owner.ID, "Domestic", &child.ID)
	if child.ParentID == nil || *child.ParentID != root.ID {
		t.Fatal("parent not persisted")
	}
	if _, err := service.Get(ctx, other.ID, root.ID); !errors.Is(err, models.ErrCategoryNotFound) {
		t.Fatal("foreign category exposed", err)
	}
	name := "Renamed"
	if _, err := service.Save(ctx, other.ID, root.ID, models.CategoryPatch{Name: &name}); !errors.Is(err, models.ErrCategoryNotFound) {
		t.Fatal("foreign write accepted", err)
	}
	if err := service.Delete(ctx, other.ID, root.ID); !errors.Is(err, models.ErrCategoryNotFound) {
		t.Fatal("foreign delete accepted", err)
	}
	if _, err := service.Save(ctx, owner.ID, defaults[0].ID, models.CategoryPatch{Name: &name}); !errors.Is(err, models.ErrCategoryReadOnly) {
		t.Fatal("system mutation accepted", err)
	}
	if err := service.Delete(ctx, owner.ID, defaults[0].ID); !errors.Is(err, models.ErrCategoryReadOnly) {
		t.Fatal("system deletion accepted", err)
	}
	if _, err := service.Save(ctx, owner.ID, root.ID, models.CategoryPatch{ParentID: models.NullableCategoryParent{Set: true, Value: &grandchild.ID}}); !errors.Is(err, models.ErrCategoryCycle) {
		t.Fatal("deep cycle accepted", err)
	}
	upperParent := strings.ToUpper(grandchild.ID)
	if _, err := service.Save(ctx, owner.ID, strings.ToUpper(root.ID), models.CategoryPatch{ParentID: models.NullableCategoryParent{Set: true, Value: &upperParent}}); !errors.Is(err, models.ErrCategoryCycle) {
		t.Fatal("mixed-case UUID cycle accepted", err)
	}
	if _, err := service.Save(ctx, owner.ID, root.ID, models.CategoryPatch{ParentID: models.NullableCategoryParent{Set: true, Value: &root.ID}}); !errors.Is(err, models.ErrCategoryCycle) {
		t.Fatal("self parent accepted", err)
	}
	foreign := create(other.ID, "Other private", nil)
	if _, err := service.Save(ctx, owner.ID, root.ID, models.CategoryPatch{ParentID: models.NullableCategoryParent{Set: true, Value: &foreign.ID}}); !errors.Is(err, models.ErrCategoryParent) {
		t.Fatal("foreign parent accepted", err)
	}
	duplicate := " travel "
	if _, err := service.Save(ctx, owner.ID, "", models.CategoryPatch{Name: &duplicate}); !errors.Is(err, models.ErrCategoryDuplicate) {
		t.Fatal("duplicate accepted", err)
	}
	create(other.ID, "Travel", nil)
	if err := service.Delete(ctx, owner.ID, root.ID); !errors.Is(err, models.ErrCategoryInUse) {
		t.Fatal("parent with children deleted", err)
	}
	color := "#123456"
	updated, err := service.Save(ctx, owner.ID, child.ID, models.CategoryPatch{Color: &color})
	if err != nil || updated.ParentID == nil || *updated.ParentID != root.ID || updated.Name != "Flights" {
		t.Fatal("partial update cleared fields", err)
	}
	updated, err = service.Save(ctx, owner.ID, child.ID, models.CategoryPatch{ParentID: models.NullableCategoryParent{Set: true}})
	if err != nil || updated.ParentID != nil {
		t.Fatal("explicit null did not clear parent", err)
	}
	if err := service.Delete(ctx, owner.ID, root.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Get(ctx, owner.ID, root.ID); !errors.Is(err, models.ErrCategoryNotFound) {
		t.Fatal("deleted category still found", err)
	}
	if _, err := auth.Pool.Exec(ctx, `INSERT INTO expenses(user_id,category_id,amount,currency,description,expense_date) VALUES($1,$2,10,'LAK','Test reference',now())`, owner.ID, grandchild.ID); err != nil {
		t.Fatal(err)
	}
	if err := service.Delete(ctx, owner.ID, grandchild.ID); !errors.Is(err, models.ErrCategoryInUse) {
		t.Fatal("expense category deleted", err)
	}
	renamed := "Local flights"
	if _, err := service.Save(ctx, owner.ID, grandchild.ID, models.CategoryPatch{Name: &renamed}); err != nil {
		t.Fatal("referenced category rename should preserve expense FK", err)
	}
	list, err := service.List(ctx, other.ID)
	if err != nil || len(list) != 7 {
		t.Fatal("list leaked another user's categories", err)
	}
	if _, err := (&UserRepository{Pool: auth.Pool}).RequestDeletion(ctx, owner.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := service.List(ctx, owner.ID); !errors.Is(err, models.ErrUnauthorized) {
		t.Fatal("inactive list permitted", err)
	}
	if _, err := service.Save(ctx, owner.ID, child.ID, models.CategoryPatch{Name: &name}); !errors.Is(err, models.ErrUnauthorized) {
		t.Fatal("inactive mutation permitted", err)
	}
}

func TestIntegrationConcurrentCategoryCyclesAndDuplicates(t *testing.T) {
	auth := integrationRepository(t)
	ctx := context.Background()
	user, err := auth.ResolveIdentity(ctx, models.Identity{Provider: "google", Subject: "category-concurrent", Name: "Owner"}, "")
	if err != nil {
		t.Fatal(err)
	}
	service := &services.CategoryService{Repo: &CategoryRepository{Pool: auth.Pool}}
	nameA, nameB := "A", "B"
	a, err := service.Save(ctx, user.ID, "", models.CategoryPatch{Name: &nameA})
	if err != nil {
		t.Fatal(err)
	}
	b, err := service.Save(ctx, user.ID, "", models.CategoryPatch{Name: &nameB})
	if err != nil {
		t.Fatal(err)
	}
	results := make(chan error, 2)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for _, pair := range [][2]string{{a.ID, b.ID}, {b.ID, a.ID}} {
		wg.Add(1)
		go func(pair [2]string) {
			defer wg.Done()
			<-start
			_, err := service.Save(ctx, user.ID, pair[0], models.CategoryPatch{ParentID: models.NullableCategoryParent{Set: true, Value: &pair[1]}})
			results <- err
		}(pair)
	}
	close(start)
	wg.Wait()
	close(results)
	succeeded, rejected := 0, 0
	for err := range results {
		if err == nil {
			succeeded++
		} else if errors.Is(err, models.ErrCategoryCycle) {
			rejected++
		} else {
			t.Fatal(err)
		}
	}
	if succeeded != 1 || rejected != 1 {
		t.Fatal("concurrent cycle was not prevented")
	}
	results = make(chan error, 2)
	name := "Concurrent name"
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := service.Save(ctx, user.ID, "", models.CategoryPatch{Name: &name})
			results <- err
		}()
	}
	wg.Wait()
	close(results)
	succeeded, rejected = 0, 0
	for err := range results {
		if err == nil {
			succeeded++
		} else if errors.Is(err, models.ErrCategoryDuplicate) {
			rejected++
		} else {
			t.Fatal(err)
		}
	}
	if succeeded != 1 || rejected != 1 {
		t.Fatal("concurrent duplicate accepted")
	}
}
