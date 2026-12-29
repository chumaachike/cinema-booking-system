package auth_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/chumaachike/cinema-booking-system/internal/auth"
	"github.com/chumaachike/cinema-booking-system/internal/testutil"
	"github.com/chumaachike/cinema-booking-system/internal/user"
)

type fakeHasher struct {
	hashErr   error
	verifyErr error
}

func (f fakeHasher) Hash(password string) (string, error) {
	if f.hashErr != nil {
		return "", f.hashErr
	}
	return "hashed:" + password, nil
}

func (f fakeHasher) Compare(hash, password string) (bool, error) {
	if f.verifyErr != nil {
		return false, f.verifyErr
	}
	if hash != "hashed:"+password {
		return false, nil
	}
	return true, nil
}

type mockTokenGenerator struct {
	token     string
	expiresAt time.Time
	err       error
	calls     []string
}

func (m *mockTokenGenerator) GenerateAccessToken(userID string) (string, time.Time, error) {
	m.calls = append(m.calls, userID)
	if m.err != nil {
		return "", time.Time{}, m.err
	}
	return m.token, m.expiresAt, nil
}

func newTestAuthService(t *testing.T, repo *testutil.MemoryRepo, hasher auth.PasswordHasher) (*auth.AuthService, *mockTokenGenerator) {
	t.Helper()

	tokenGen := &mockTokenGenerator{
		token:     "test-jwt-token",
		expiresAt: time.Now().Add(10 * time.Minute),
	}
	return auth.NewAuthService(repo, hasher, tokenGen), tokenGen
}

func TestUserService_Register_DuplicateEmail(t *testing.T) {
	repo := testutil.NewMemoryRepo()
	svc, _ := newTestAuthService(t, repo, fakeHasher{})

	in := auth.RegisterRequest{
		FirstName: "Grace",
		LastName:  "Hopper",
		Email:     "grace@example.com",
		Password:  "password123",
	}
	if _, err := svc.Register(context.Background(), in); err != nil {
		t.Fatalf("first Register: %v", err)
	}

	_, err := svc.Register(context.Background(), in)
	if !errors.Is(err, user.ErrEmailAlreadyExists) {
		t.Fatalf("second Register error = %v, want ErrEmailAlreadyExists", err)
	}
}

func TestUserService_Register_HasherError(t *testing.T) {
	boom := errors.New("hash failure")
	svc, _ := newTestAuthService(t, testutil.NewMemoryRepo(), fakeHasher{hashErr: boom})

	_, err := svc.Register(context.Background(), auth.RegisterRequest{
		FirstName: "Grace",
		LastName:  "Hopper",
		Email:     "grace@example.com",
		Password:  "password123",
	})
	if !errors.Is(err, boom) {
		t.Fatalf("error = %v, want wrapped %v", err, boom)
	}
}

func TestUserService_Authenticate_Cases(t *testing.T) {
	seed := func(t *testing.T, active bool) (*testutil.MemoryRepo, *auth.AuthService, *mockTokenGenerator) {
		t.Helper()
		repo := testutil.NewMemoryRepo()

		u := &user.User{
			ID:           uuid.New(),
			FirstName:    "Ada",
			LastName:     "Lovelace",
			Email:        "ada@example.com",
			PasswordHash: "hashed:secret123",
			Role:         user.RoleCustomer,
			IsActive:     active,
		}

		if err := repo.Create(context.Background(), u); err != nil {
			t.Fatalf("failed to seed repository: %v", err)
		}

		tokenGen := &mockTokenGenerator{
			token:     "test-jwt-token",
			expiresAt: time.Now().Add(10 * time.Minute),
		}
		return repo, auth.NewAuthService(repo, fakeHasher{}, tokenGen), tokenGen
	}

	t.Run("success with unnormalized email", func(t *testing.T) {
		_, svc, tokenGen := seed(t, true)
		loginResponse, err := svc.Login(context.Background(), auth.LoginRequest{Email: "  ADA@example.com ", Password: "secret123"})
		if err != nil {
			t.Fatalf("Login() error = %v, want nil", err)
		}
		if loginResponse == nil {
			t.Fatal("Login() returned nil response")
		}
		if loginResponse.AccessToken != "test-jwt-token" {
			t.Fatalf("AccessToken = %q, want %q", loginResponse.AccessToken, "test-jwt-token")
		}
		if len(tokenGen.calls) != 1 {
			t.Fatalf("GenerateAccessToken calls = %d, want 1", len(tokenGen.calls))
		}
	})

	t.Run("unknown email returns ErrInvalidCredentials", func(t *testing.T) {
		_, svc, _ := seed(t, false)
		_, err := svc.Login(context.Background(), auth.LoginRequest{Email: "nobody@example.com", Password: "secret123"})
		if !errors.Is(err, user.ErrInvalidCredentials) {
			t.Fatalf("error = %v, want ErrInvalidCredentials", err)
		}
	})

	t.Run("wrong password returns ErrInvalidCredentials", func(t *testing.T) {
		_, svc, _ := seed(t, true)
		_, err := svc.Login(context.Background(), auth.LoginRequest{Email: "ada@example.com", Password: "wrong"})
		if !errors.Is(err, user.ErrInvalidCredentials) {
			t.Fatalf("error = %v, want ErrInvalidCredentials", err)
		}
	})

	t.Run("inactive user returns ErrInvalidCredentials", func(t *testing.T) {
		_, svc, _ := seed(t, false)
		_, err := svc.Login(context.Background(), auth.LoginRequest{Email: "ada@example.com", Password: "secret123"})
		if !errors.Is(err, user.ErrInActiveUser) {
			t.Fatalf("error = %v, want ErrInActiveUser", err)
		}
	})
}

func TestUserService_ConcurrentRegister_RaceSafe(t *testing.T) {
	svc, _ := newTestAuthService(t, testutil.NewMemoryRepo(), fakeHasher{})

	const workers = 20
	var wg sync.WaitGroup
	results := make(chan error, workers)

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			_, err := svc.Register(context.Background(), auth.RegisterRequest{
				FirstName: "User",
				LastName:  strings.Repeat("x", 1),
				Email:     "same@example.com",
				Password:  "password123",
			})
			results <- err
		}(i)
	}

	wg.Wait()
	close(results)

	var successes, conflicts int
	for err := range results {
		switch {
		case err == nil:
			successes++
		case errors.Is(err, user.ErrEmailAlreadyExists):
			conflicts++
		default:
			t.Fatalf("unexpected error: %v", err)
		}
	}

	if successes != 1 || conflicts != workers-1 {
		t.Fatalf("successes=%d conflicts=%d, want 1 and %d", successes, conflicts, workers-1)
	}
}
