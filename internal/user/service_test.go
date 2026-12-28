package user_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/chumaachike/cinema-booking-system/internal/user"
	"github.com/google/uuid"
)

type memoryRepo struct {
	mu      sync.RWMutex
	byID    map[uuid.UUID]*user.User
	byEmail map[string]*user.User
	create  func(ctx context.Context, u *user.User) error
}

func newMemoryRepo() *memoryRepo {
	return &memoryRepo{
		byID:    make(map[uuid.UUID]*user.User),
		byEmail: make(map[string]*user.User),
	}
}

func (m *memoryRepo) Create(ctx context.Context, u *user.User) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if m.create != nil {
		return m.create(ctx, u)
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.byEmail[u.Email]; exists {
		return user.ErrEmailAlreadyExists
	}

	copyUser := *u
	if copyUser.ID == uuid.Nil {
		copyUser.ID = uuid.New()
	}
	m.byID[copyUser.ID] = &copyUser
	m.byEmail[copyUser.Email] = &copyUser

	u.ID = copyUser.ID
	return nil
}

func (m *memoryRepo) GetByID(ctx context.Context, id uuid.UUID) (*user.User, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	u, ok := m.byID[id]
	if !ok {
		return nil, user.ErrUserNotFound
	}
	copyUser := *u
	return &copyUser, nil
}

func (m *memoryRepo) GetByEmail(ctx context.Context, email string) (*user.User, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	u, ok := m.byEmail[email]
	if !ok {
		return nil, user.ErrUserNotFound
	}
	copyUser := *u
	return &copyUser, nil
}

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

func newTestService(t *testing.T, repo user.UserRepository, hasher user.PasswordHasher) (*user.UserService, *mockTokenGenerator) {
	t.Helper()
	tokenGen := &mockTokenGenerator{
		token:     "test-jwt-token",
		expiresAt: time.Date(2026, 12, 27, 15, 0, 0, 0, time.UTC),
	}
	return user.NewUserService(repo, hasher, tokenGen), tokenGen
}

func TestUserService_Register_DuplicateEmail(t *testing.T) {
	repo := newMemoryRepo()
	svc, _ := newTestService(t, repo, fakeHasher{})

	in := user.RegisterRequest{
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
	svc, _ := newTestService(t, newMemoryRepo(), fakeHasher{hashErr: boom})

	_, err := svc.Register(context.Background(), user.RegisterRequest{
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
	seed := func(t *testing.T, active bool) (*memoryRepo, *user.UserService, *mockTokenGenerator) {
		t.Helper()
		repo := newMemoryRepo()
		id := uuid.New()
		repo.byID[id] = &user.User{
			ID:           id,
			FirstName:    "Ada",
			LastName:     "Lovelace",
			Email:        "ada@example.com",
			PasswordHash: "hashed:secret123",
			Role:         user.RoleCustomer,
			IsActive:     active,
		}
		repo.byEmail["ada@example.com"] = repo.byID[id]
		tokenGen := &mockTokenGenerator{
			token:     "test-jwt-token",
			expiresAt: time.Date(2026, 12, 27, 15, 0, 0, 0, time.UTC),
		}
		return repo, user.NewUserService(repo, fakeHasher{}, tokenGen), tokenGen
	}

	t.Run("success with unnormalized email", func(t *testing.T) {
		_, svc, tokenGen := seed(t, true)
		loginResponse, err := svc.Login(context.Background(), user.LoginRequest{Email: "  ADA@example.com ", Password: "secret123"})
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
		_, err := svc.Login(context.Background(), user.LoginRequest{Email: "nobody@example.com", Password: "secret123"})
		if !errors.Is(err, user.ErrInvalidCredentials) {
			t.Fatalf("error = %v, want ErrInvalidCredentials", err)
		}
	})

	t.Run("wrong password returns ErrInvalidCredentials", func(t *testing.T) {
		_, svc, _ := seed(t, true)
		_, err := svc.Login(context.Background(), user.LoginRequest{Email: "ada@example.com", Password: "wrong"})
		if !errors.Is(err, user.ErrInvalidCredentials) {
			t.Fatalf("error = %v, want ErrInvalidCredentials", err)
		}
	})

	t.Run("inactive user returns ErrInvalidCredentials", func(t *testing.T) {
		_, svc, _ := seed(t, false)
		_, err := svc.Login(context.Background(), user.LoginRequest{Email: "ada@example.com", Password: "secret123"})
		if !errors.Is(err, user.ErrInActiveUser) {
			t.Fatalf("error = %v, want ErrInActiveUser", err)
		}
	})
}

func TestUserService_GetByID_ValidationAndPropagation(t *testing.T) {
	svc, _ := newTestService(t, newMemoryRepo(), fakeHasher{})

	if _, err := svc.GetByID(context.Background(), uuid.Nil); !errors.Is(err, user.ErrInvalidInput) {
		t.Fatalf("uuid.Nil error = %v, want ErrInvalidInput", err)
	}

	if _, err := svc.GetByID(context.Background(), uuid.New()); !errors.Is(err, user.ErrUserNotFound) {
		t.Fatalf("missing ID error = %v, want ErrUserNotFound", err)
	}
}

func TestUserService_ConcurrentRegister_RaceSafe(t *testing.T) {
	svc, _ := newTestService(t, newMemoryRepo(), fakeHasher{})

	const workers = 20
	var wg sync.WaitGroup
	results := make(chan error, workers)

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			_, err := svc.Register(context.Background(), user.RegisterRequest{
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
