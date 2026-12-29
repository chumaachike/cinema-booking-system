package user_test

import (
	"context"
	"errors"
	"testing"

	"github.com/chumaachike/cinema-booking-system/internal/testutil"
	"github.com/chumaachike/cinema-booking-system/internal/user"
	"github.com/google/uuid"
)

func newTestUserService(t *testing.T, repo *testutil.MemoryRepo) *user.UserService {
	t.Helper()
	return user.NewUserService(repo)
}
func TestUserService_GetByID_ValidationAndPropagation(t *testing.T) {
	svc := newTestUserService(t, testutil.NewMemoryRepo())

	if _, err := svc.GetByID(context.Background(), uuid.Nil); !errors.Is(err, user.ErrInvalidInput) {
		t.Fatalf("uuid.Nil error = %v, want ErrInvalidInput", err)
	}

	if _, err := svc.GetByID(context.Background(), uuid.New()); !errors.Is(err, user.ErrUserNotFound) {
		t.Fatalf("missing ID error = %v, want ErrUserNotFound", err)
	}
}
