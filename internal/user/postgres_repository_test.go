//go:build postgre_integration

package user_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/chumaachike/cinema-booking-system/internal/user"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func newTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_URL")

	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping integration test")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("pgxpool.New: %v", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		t.Fatalf("pool ping: %v", err)
	}

	t.Cleanup(pool.Close)
	return pool
}

func uniqueEmail(prefix string) string {
	return prefix + "+" + uuid.NewString() + "@example.com"
}

func cleanupUserByEmail(t *testing.T, pool *pgxpool.Pool, email string) {
	t.Helper()

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cancel()

		_, err := pool.Exec(
			ctx,
			"DELETE FROM users WHERE email = $1",
			email,
		)

		if err != nil {
			t.Errorf("failed to clean up test user: %v", err)
		}
	})
}

func TestUserRepository_CreateAndFetch(t *testing.T) {
	pool := newTestPool(t)
	repo := user.NewUserRepository(pool)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	email := uniqueEmail("create")
	u := &user.User{
		FirstName:    "Ada",
		LastName:     "Lovelace",
		Email:        email,
		PasswordHash: "$2a$12$examplehashvalueforintegrationtest",
		PhoneNumber:  "+441234567890",
		Role:         user.RoleCustomer,
		IsActive:     true,
	}

	if err := repo.Create(ctx, u); err != nil {
		t.Fatalf("Create: unexpected error: %v", err)
	}

	cleanupUserByEmail(t, pool, u.Email)

	if u.ID == uuid.Nil {
		t.Fatal("Create: expected non-nil ID")
	}
	if u.CreatedAt.IsZero() || u.UpdatedAt.IsZero() {
		t.Fatalf("Create: expected CreatedAt and UpdatedAt to be populated, got %v / %v", u.CreatedAt, u.UpdatedAt)
	}
	byID, err := repo.GetByID(ctx, u.ID)
	if err != nil {
		t.Fatalf("GetByID: unexpected error: %v", err)
	}
	assertUserEqual(t, u, byID)

	byEmail, err := repo.GetByEmail(ctx, email)
	if err != nil {
		t.Fatalf("GetByEmail: unexpected error: %v", err)
	}
	assertUserEqual(t, u, byEmail)
}

func TestUserRepository__CreateDuplicateEmailReturnsErrEmailAlreadyExists(t *testing.T) {
	pool := newTestPool(t)
	repo := user.NewUserRepository(pool)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	email := uniqueEmail("dup")
	first := &user.User{
		FirstName:    "Grace",
		LastName:     "Hopper",
		Email:        email,
		PasswordHash: "hash-1",
		PhoneNumber:  "+441111111111",
		Role:         user.RoleCustomer,
		IsActive:     true,
	}
	if err := repo.Create(ctx, first); err != nil {
		t.Fatalf("first Create: unexpected error: %v", err)
	}

	cleanupUserByEmail(t, pool, first.Email)

	duplicate := &user.User{
		FirstName:    "Grace",
		LastName:     "Hopper",
		Email:        email,
		PasswordHash: "hash-2",
		PhoneNumber:  "+442222222222",
		Role:         user.RoleCustomer,
		IsActive:     true,
	}
	err := repo.Create(ctx, duplicate)
	if err == nil {
		t.Fatal("duplicate Create: expected error, got nil")
	}
	assertErrorIs(t, err, user.ErrEmailAlreadyExists)
}

func TestUserRepository_GetByIDNotFound(t *testing.T) {
	pool := newTestPool(t)
	repo := user.NewUserRepository(pool)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := repo.GetByID(ctx, uuid.New())
	if err == nil {
		t.Fatal("GetByID: expected error, got nil")
	}
	assertErrorIs(t, err, user.ErrUserNotFound)
}

func TestUserRepository_GetByEmailNotFound(t *testing.T) {
	pool := newTestPool(t)
	repo := user.NewUserRepository(pool)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := repo.GetByEmail(ctx, uniqueEmail("missing"))
	if err == nil {
		t.Fatal("GetByEmail: expected error, got nil")
	}
	assertErrorIs(t, err, user.ErrUserNotFound)
}

func TestUserRepository_CanceledContextFailsPromptly(t *testing.T) {
	pool := newTestPool(t)
	repo := user.NewUserRepository(pool)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := repo.GetByID(ctx, uuid.New())
	if err == nil {
		t.Fatal("GetByID with canceled context: expected error, got nil")
	}
	assertErrorIs(t, err, context.Canceled)
}

func assertUserEqual(t *testing.T, want, got *user.User) {
	t.Helper()

	if got.ID != want.ID {
		t.Errorf("ID = %s, want %s", got.ID, want.ID)
	}
	if got.FirstName != want.FirstName {
		t.Errorf("FirstName = %q, want %q", got.FirstName, want.FirstName)
	}
	if got.LastName != want.LastName {
		t.Errorf("LastName = %q, want %q", got.LastName, want.LastName)
	}
	if got.Email != want.Email {
		t.Errorf("Email = %q, want %q", got.Email, want.Email)
	}
	if got.PasswordHash != want.PasswordHash {
		t.Errorf("PasswordHash = %q, want %q", got.PasswordHash, want.PasswordHash)
	}
	if got.PhoneNumber != want.PhoneNumber {
		t.Errorf("PhoneNumber = %q, want %q", got.PhoneNumber, want.PhoneNumber)
	}
	if got.Role != want.Role {
		t.Errorf("Role = %v, want %v", got.Role, want.Role)
	}
	if got.IsActive != want.IsActive {
		t.Errorf("IsActive = %t, want %t", got.IsActive, want.IsActive)
	}
	if !got.CreatedAt.Equal(want.CreatedAt) {
		t.Errorf("CreatedAt = %v, want %v", got.CreatedAt, want.CreatedAt)
	}
	if !got.UpdatedAt.Equal(want.UpdatedAt) {
		t.Errorf("UpdatedAt = %v, want %v", got.UpdatedAt, want.UpdatedAt)
	}
}

func assertErrorIs(t *testing.T, got, target error) {
	t.Helper()
	if !errors.Is(got, target) {
		t.Fatalf("error = %v, want errors.Is(_, %v)", got, target)
	}
}
