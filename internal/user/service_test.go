package user_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"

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

func (f fakeHasher) Compare(hash, password string) error {
	if f.verifyErr != nil {
		return f.verifyErr
	}
	if hash != "hashed:"+password {
		return errors.New("mismatch")
	}
	return nil
}

func TestUserService_Register_SuccessAndNormalization(t *testing.T) {
	repo := newMemoryRepo()
	svc := user.NewUserService(repo, fakeHasher{})

	u, err := svc.Register(context.Background(), user.RegisterRequest{
		FirstName:   "  Ada  ",
		LastName:    " Lovelace ",
		Email:       "  ADA@Example.COM ",
		Password:    "supersecret123",
		PhoneNumber: " +441234567890 ",
	})
	if err != nil {
		t.Fatalf("Register: unexpected error: %v", err)
	}

	if u.ID == uuid.Nil {
		t.Fatal("expected generated ID")
	}
	if u.FirstName != "Ada" || u.LastName != "Lovelace" {
		t.Fatalf("names not trimmed: %q %q", u.FirstName, u.LastName)
	}
	if u.Email != "ada@example.com" {
		t.Fatalf("email = %q, want ada@example.com", u.Email)
	}
	if u.PhoneNumber != "+441234567890" {
		t.Fatalf("phone = %q, want +441234567890", u.PhoneNumber)
	}
	if u.PasswordHash != "hashed:supersecret123" {
		t.Fatalf("PasswordHash = %q", u.PasswordHash)
	}
	if u.Role != user.RoleCustomer {
		t.Fatalf("Role = %v, want %v", u.Role, user.RoleCustomer)
	}
	if u.IsActive {
		t.Fatal("expected IsActive to be false")
	}
}

func TestUserService_Register_ValidationFailures(t *testing.T) {
	tests := []struct {
		name string
		in   user.RegisterRequest
	}{
		{
			name: "missing first name",
			in:   user.RegisterRequest{LastName: "Hopper", Email: "g@example.com", Password: "password123"},
		},
		{
			name: "missing last name",
			in:   user.RegisterRequest{FirstName: "Grace", Email: "g@example.com", Password: "password123"},
		},
		{
			name: "missing email",
			in:   user.RegisterRequest{FirstName: "Grace", LastName: "Hopper", Password: "password123"},
		},
		{
			name: "short password",
			in:   user.RegisterRequest{FirstName: "Grace", LastName: "Hopper", Email: "g@example.com", Password: "short"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := user.NewUserService(newMemoryRepo(), fakeHasher{})
			_, err := svc.Register(context.Background(), tc.in)
			if !errors.Is(err, user.ErrInvalidInput) {
				t.Fatalf("error = %v, want ErrInvalidInput", err)
			}
		})
	}
}

func TestUserService_Register_DuplicateEmail(t *testing.T) {
	repo := newMemoryRepo()
	svc := user.NewUserService(repo, fakeHasher{})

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
	svc := user.NewUserService(newMemoryRepo(), fakeHasher{hashErr: boom})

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
	seed := func(t *testing.T, active bool) (*memoryRepo, *user.UserService) {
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
		return repo, user.NewUserService(repo, fakeHasher{})
	}

	t.Run("success with unnormalized email", func(t *testing.T) {
		_, svc := seed(t, true)
		u, err := svc.Authenticate(context.Background(), "  ADA@example.com ", "secret123")
		if err != nil {
			t.Fatalf("Authenticate: %v", err)
		}
		if u.Email != "ada@example.com" {
			t.Fatalf("email = %q", u.Email)
		}
	})

	t.Run("unknown email returns ErrInvalidCredentials", func(t *testing.T) {
		_, svc := seed(t, true)
		_, err := svc.Authenticate(context.Background(), "nobody@example.com", "secret123")
		if !errors.Is(err, user.ErrInvalidCredentials) {
			t.Fatalf("error = %v, want ErrInvalidCredentials", err)
		}
	})

	t.Run("wrong password returns ErrInvalidCredentials", func(t *testing.T) {
		_, svc := seed(t, true)
		_, err := svc.Authenticate(context.Background(), "ada@example.com", "wrong")
		if !errors.Is(err, user.ErrInvalidCredentials) {
			t.Fatalf("error = %v, want ErrInvalidCredentials", err)
		}
	})

	t.Run("inactive user returns ErrInvalidCredentials", func(t *testing.T) {
		_, svc := seed(t, false)
		_, err := svc.Authenticate(context.Background(), "ada@example.com", "secret123")
		if !errors.Is(err, user.ErrInvalidCredentials) {
			t.Fatalf("error = %v, want ErrInvalidCredentials", err)
		}
	})
}

func TestUserService_GetByID_ValidationAndPropagation(t *testing.T) {
	repo := newMemoryRepo()
	svc := user.NewUserService(repo, fakeHasher{})

	if _, err := svc.GetByID(context.Background(), uuid.Nil); !errors.Is(err, user.ErrInvalidInput) {
		t.Fatalf("uuid.Nil error = %v, want ErrInvalidInput", err)
	}

	if _, err := svc.GetByID(context.Background(), uuid.New()); !errors.Is(err, user.ErrUserNotFound) {
		t.Fatalf("missing ID error = %v, want ErrUserNotFound", err)
	}
}

func TestUserService_ConcurrentRegister_RaceSafe(t *testing.T) {
	repo := newMemoryRepo()
	svc := user.NewUserService(repo, fakeHasher{})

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
