package user

import (
	"context"

	"github.com/google/uuid"
)

type UserRepository interface {
	Create(context.Context, *User) error
	GetByID(context.Context, uuid.UUID) (*User, error)
	GetByEmail(context.Context, string) (*User, error)
}
