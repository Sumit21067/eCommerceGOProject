package service

import (
	"errors"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"ecommerce-go/internal/model"
)

// mockUserRepo simulates MySQL in memory for fast unit tests
type mockUserRepo struct {
	users map[string]model.User
}

func newMockUserRepo() *mockUserRepo {
	return &mockUserRepo{users: make(map[string]model.User)}
}

func (m *mockUserRepo) Create(user model.User) (model.User, error) {
	if _, exists := m.users[user.Email]; exists {
		return model.User{}, errors.New("duplicate email")
	}
	user.ID = uint(len(m.users) + 1)
	m.users[user.Email] = user
	return user, nil
}

func (m *mockUserRepo) FindByEmail(email string) (model.User, error) {
	u, exists := m.users[email]
	if !exists {
		return model.User{}, errors.New("record not found")
	}
	return u, nil
}

func TestUserService_RegisterAndLogin(t *testing.T) {
	repo := newMockUserRepo()
	svc := NewUserService(repo)

	// 1. Validation check: short password should fail
	_, err := svc.Register("Sumit", "sumit@test.com", "123")
	if err == nil {
		t.Fatal("expected error for password shorter than 6 chars, got nil")
	}

	// 2. Successful registration
	created, err := svc.Register("Sumit", "sumit@test.com", "secret123")
	if err != nil {
		t.Fatalf("unexpected registration error: %v", err)
	}
	if created.Role != "customer" {
		t.Errorf("expected default role 'customer', got '%s'", created.Role)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(created.PasswordHash), []byte("secret123")); err != nil {
		t.Errorf("stored password hash does not match raw password: %v", err)
	}

	// 3. Login with wrong password should fail
	_, err = svc.Login("sumit@test.com", "wrongpass")
	if err == nil {
		t.Fatal("expected error on invalid password, got nil")
	}

	// 4. Login with valid credentials should return a non-empty JWT
	token, err := svc.Login("sumit@test.com", "secret123")
	if err != nil {
		t.Fatalf("unexpected login error: %v", err)
	}
	if token == "" {
		t.Fatal("expected valid JWT token string, got empty string")
	}
}