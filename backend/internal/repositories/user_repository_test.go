package repositories

import (
	"context"
	"errors"
	"myexpense/backend/internal/models"
	"myexpense/backend/internal/services"
	"testing"
	"time"
)

func TestIntegrationProfilePersistenceAndOwnership(t *testing.T) {
	auth := integrationRepository(t)
	repo := &UserRepository{Pool: auth.Pool}
	ctx := context.Background()
	user, err := auth.ResolveIdentity(ctx, models.Identity{Provider: "google", Subject: "profile-owner", Name: "Original", Email: "owner@example.com", Picture: "https://example.com/original.png"}, "")
	if err != nil {
		t.Fatal(err)
	}
	other, err := auth.ResolveIdentity(ctx, models.Identity{Provider: "line", Subject: "other-user", Name: "Other"}, "")
	if err != nil {
		t.Fatal(err)
	}
	name := "Updated owner"
	updated, err := repo.UpdateProfile(ctx, user.ID, models.ProfilePatch{DisplayName: &name})
	if err != nil {
		t.Fatal(err)
	}
	if updated.DisplayName != name || updated.Email != user.Email || updated.AvatarURL != user.AvatarURL || updated.Status != "active" || !updated.CreatedAt.Equal(user.CreatedAt) || updated.UpdatedAt.Before(user.UpdatedAt) {
		t.Fatal("profile patch changed immutable fields")
	}
	empty := ""
	if _, err := repo.UpdateProfile(ctx, user.ID, models.ProfilePatch{AvatarURL: &empty}); err != nil {
		t.Fatal(err)
	}
	saved, err := auth.User(ctx, user.ID)
	if err != nil || saved.AvatarURL != "" || saved.DisplayName != name {
		t.Fatal("profile was not persisted")
	}
	unchanged, err := auth.User(ctx, other.ID)
	if err != nil || unchanged.DisplayName != "Other" {
		t.Fatal("another user was modified")
	}
	reloaded, err := auth.ResolveIdentity(ctx, models.Identity{Provider: "google", Subject: "profile-owner", Name: "Provider name", Email: "owner@example.com", Picture: "https://example.com/provider.png"}, "")
	if err != nil || reloaded.DisplayName != name || reloaded.AvatarURL != "" {
		t.Fatal("OAuth sign-in overwrote user profile preferences")
	}
	accounts, err := auth.Accounts(ctx, user.ID)
	if err != nil || len(accounts) != 1 || accounts[0].Email != "owner@example.com" {
		t.Fatal("OAuth identity email changed")
	}
}

func TestIntegrationDeletionRollsBackWhenSessionRevocationFails(t *testing.T) {
	auth := integrationRepository(t)
	repo := &UserRepository{Pool: auth.Pool}
	ctx := context.Background()
	user, err := auth.ResolveIdentity(ctx, models.Identity{Provider: "google", Subject: "rollback-owner", Name: "Keep active"}, "")
	if err != nil {
		t.Fatal(err)
	}
	session, err := auth.CreateSession(ctx, user.ID, services.TokenHash("rollback-refresh"), time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	_, err = auth.Pool.Exec(ctx, `CREATE FUNCTION fail_test_revocation() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'simulated session revocation failure'; END $$;
 CREATE TRIGGER fail_revocation BEFORE UPDATE ON refresh_token_sessions FOR EACH ROW EXECUTE FUNCTION fail_test_revocation();`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.RequestDeletion(ctx, user.ID); err == nil {
		t.Fatal("deletion succeeded despite failed revocation")
	}
	if _, err := auth.User(ctx, user.ID); err != nil {
		t.Fatal("account status was not rolled back")
	}
	if _, err := auth.ActiveSession(ctx, session.ID); err != nil {
		t.Fatal("session was revoked despite rollback")
	}
	var pending bool
	if err := auth.Pool.QueryRow(ctx, "SELECT deletion_requested_at IS NOT NULL FROM users WHERE id=$1", user.ID).Scan(&pending); err != nil || pending {
		t.Fatal("request timestamp persisted after rollback")
	}
}

func TestIntegrationDeletionDisablesAccountAndRevokesAllSessions(t *testing.T) {
	auth := integrationRepository(t)
	repo := &UserRepository{Pool: auth.Pool}
	ctx := context.Background()
	identity := models.Identity{Provider: "google", Subject: "deletion-owner", Name: "Owner"}
	user, err := auth.ResolveIdentity(ctx, identity, "")
	if err != nil {
		t.Fatal(err)
	}
	other, err := auth.ResolveIdentity(ctx, models.Identity{Provider: "line", Subject: "keep-other-user", Name: "Other"}, "")
	if err != nil {
		t.Fatal(err)
	}
	first, err := auth.CreateSession(ctx, user.ID, services.TokenHash("deletion-first"), time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	second, err := auth.CreateSession(ctx, user.ID, services.TokenHash("deletion-second"), time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	otherSession, err := auth.CreateSession(ctx, other.ID, services.TokenHash("other-session"), time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	_, err = auth.Pool.Exec(ctx, "INSERT INTO expenses(user_id,category_id,amount,currency,description,expense_date) SELECT $1,id,50,'THB','Keep pending erasure',now() FROM categories WHERE name='Food' AND user_id IS NULL", user.ID)
	if err != nil {
		t.Fatal(err)
	}
	request, err := repo.RequestDeletion(ctx, user.ID)
	if err != nil || request.Status != "pending_deletion" || request.RequestedAt.IsZero() {
		t.Fatalf("request was not persisted: %v", err)
	}
	repeated, err := repo.RequestDeletion(ctx, user.ID)
	if err != nil || !repeated.RequestedAt.Equal(request.RequestedAt) {
		t.Fatal("repeated deletion request changed the timestamp")
	}
	for _, id := range []string{first.ID, second.ID} {
		if _, err := auth.ActiveSession(ctx, id); !errors.Is(err, models.ErrUnauthorized) {
			t.Fatal("account session not revoked")
		}
	}
	if _, err := auth.ActiveSession(ctx, otherSession.ID); err != nil {
		t.Fatal("other account session revoked")
	}
	if _, err := auth.User(ctx, user.ID); !errors.Is(err, models.ErrUnauthorized) {
		t.Fatal("pending account remains accessible")
	}
	if _, err := auth.ResolveIdentity(ctx, identity, ""); !errors.Is(err, models.ErrUnauthorized) {
		t.Fatal("OAuth recreated a pending-deletion account")
	}
	name := "Cannot edit"
	if _, err := repo.UpdateProfile(ctx, user.ID, models.ProfilePatch{DisplayName: &name}); !errors.Is(err, models.ErrUnauthorized) {
		t.Fatal("inactive profile updated")
	}
	var count int
	if err := auth.Pool.QueryRow(ctx, "SELECT count(*) FROM expenses WHERE user_id=$1", user.ID).Scan(&count); err != nil || count != 1 {
		t.Fatal("deletion request erased financial records prematurely")
	}
}
