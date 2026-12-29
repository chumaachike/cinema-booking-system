package testutil

import (
	"context"
	"sync"

	"github.com/chumaachike/cinema-booking-system/internal/user"
	"github.com/google/uuid"
)

type MemoryRepo struct {
	mu      sync.RWMutex
	byID    map[uuid.UUID]*user.User
	byEmail map[string]*user.User
	create  func(ctx context.Context, u *user.User) error
}

func NewMemoryRepo() *MemoryRepo {
	return &MemoryRepo{
		byID:    make(map[uuid.UUID]*user.User),
		byEmail: make(map[string]*user.User),
	}
}

func (m *MemoryRepo) Create(ctx context.Context, u *user.User) error {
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

func (m *MemoryRepo) GetByID(ctx context.Context, id uuid.UUID) (*user.User, error) {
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

func (m *MemoryRepo) GetByEmail(ctx context.Context, email string) (*user.User, error) {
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
