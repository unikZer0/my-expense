package services

import (
	"context"
	"errors"
	"myexpense/backend/internal/models"
	"strings"
	"testing"
)

type fakeUserRepository struct {
	called bool
	userID string
	patch  models.ProfilePatch
}

func (r *fakeUserRepository) UpdateProfile(_ context.Context, id string, patch models.ProfilePatch) (models.User, error) {
	r.called = true
	r.userID = id
	r.patch = patch
	return models.User{ID: id}, nil
}
func (r *fakeUserRepository) RequestDeletion(_ context.Context, id string) (models.AccountDeletion, error) {
	r.called = true
	r.userID = id
	return models.AccountDeletion{UserID: id, Status: "pending_deletion"}, nil
}
func stringPointer(value string) *string { return &value }

func TestProfileValidation(t *testing.T) {
	for _, test := range []struct {
		name  string
		patch models.ProfilePatch
		valid bool
	}{
		{"trimmed name", models.ProfilePatch{DisplayName: stringPointer("  ชื่อผู้ใช้  ")}, true},
		{"empty name", models.ProfilePatch{DisplayName: stringPointer(" ")}, false},
		{"too long", models.ProfilePatch{DisplayName: stringPointer(strings.Repeat("ก", 81))}, false},
		{"control characters", models.ProfilePatch{DisplayName: stringPointer("Name\nInjected")}, false},
		{"secure avatar", models.ProfilePatch{AvatarURL: stringPointer("https://example.com/avatar.png")}, true},
		{"clear avatar", models.ProfilePatch{AvatarURL: stringPointer("")}, true},
		{"insecure avatar", models.ProfilePatch{AvatarURL: stringPointer("http://example.com/avatar.png")}, false},
		{"script avatar", models.ProfilePatch{AvatarURL: stringPointer("javascript:alert(1)")}, false},
		{"embedded credentials", models.ProfilePatch{AvatarURL: stringPointer("https://user:password@example.com/image")}, false},
		{"oversize avatar", models.ProfilePatch{AvatarURL: stringPointer("https://example.com/" + strings.Repeat("a", 2048))}, false},
		{"empty patch", models.ProfilePatch{}, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			repo := &fakeUserRepository{}
			service := &UserService{Repo: repo}
			_, err := service.UpdateProfile(context.Background(), "current-user", test.patch)
			if (err == nil) != test.valid || repo.called != test.valid {
				t.Fatalf("unexpected validation result: %v", err)
			}
			if !test.valid {
				var validation *models.ValidationError
				if !errors.As(err, &validation) || len(validation.Fields) == 0 {
					t.Fatal("missing field validation details")
				}
			}
			if test.valid && repo.userID != "current-user" {
				t.Fatal("wrong owner")
			}
			if test.name == "trimmed name" && *repo.patch.DisplayName != "ชื่อผู้ใช้" {
				t.Fatal("name not trimmed")
			}
		})
	}
}

func TestDeletionRequiresTypedConfirmation(t *testing.T) {
	for _, confirmation := range []string{"", "delete", "DELETE ", "DELETE"} {
		repo := &fakeUserRepository{}
		service := &UserService{Repo: repo}
		_, err := service.RequestDeletion(context.Background(), "current-user", confirmation)
		if (err == nil) != (confirmation == "DELETE") || repo.called != (confirmation == "DELETE") {
			t.Fatal("invalid deletion confirmation accepted")
		}
	}
	repo := &fakeUserRepository{}
	_, err := (&UserService{Repo: repo}).RequestDeletion(context.Background(), "", "DELETE")
	if !errors.Is(err, models.ErrUnauthorized) || repo.called {
		t.Fatal("anonymous deletion accepted")
	}
}
