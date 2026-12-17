package auth_test

import (
	"testing"
	"time"

	"student-e-portfolio-system/backend/internal/auth"
	"student-e-portfolio-system/backend/internal/models"
)

func TestHashAndCheckPassword(t *testing.T) {
	password := "StrongPass123!"

	hash, err := auth.HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword returned error: %v", err)
	}
	if hash == password {
		t.Fatalf("expected hashed password to differ from plaintext")
	}

	if err := auth.CheckPassword(password, hash); err != nil {
		t.Fatalf("expected password verification to succeed, got error: %v", err)
	}

	if err := auth.CheckPassword("WrongPassword", hash); err == nil {
		t.Fatalf("expected wrong password verification to fail")
	}
}

func TestTokenManagerGenerateAndValidate(t *testing.T) {
	tm := auth.NewTokenManager("test-secret-key", time.Hour)
	user := &models.User{
		ID:       42,
		FullName: "Murat Tamerlan",
		Email:    "murat@example.edu",
		Role:     models.RoleStudent,
	}

	token, err := tm.GenerateToken(user)
	if err != nil {
		t.Fatalf("GenerateToken returned error: %v", err)
	}

	claims, err := tm.ValidateToken(token)
	if err != nil {
		t.Fatalf("ValidateToken returned error: %v", err)
	}
	if claims.UserID != user.ID {
		t.Fatalf("expected user_id %d, got %d", user.ID, claims.UserID)
	}
	if claims.Email != user.Email {
		t.Fatalf("expected email %q, got %q", user.Email, claims.Email)
	}
	if claims.Role != user.Role {
		t.Fatalf("expected role %q, got %q", user.Role, claims.Role)
	}
}

func TestTokenManagerRejectsInvalidSecret(t *testing.T) {
	issuer := auth.NewTokenManager("secret-a", time.Hour)
	verifier := auth.NewTokenManager("secret-b", time.Hour)

	token, err := issuer.GenerateToken(&models.User{
		ID:    1,
		Email: "student@example.edu",
		Role:  models.RoleStudent,
	})
	if err != nil {
		t.Fatalf("GenerateToken returned error: %v", err)
	}

	if _, err := verifier.ValidateToken(token); err == nil {
		t.Fatalf("expected token signed with different secret to be rejected")
	}
}
