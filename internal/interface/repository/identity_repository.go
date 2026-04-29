package repository

import (
	"context"

	"dift_backend_auth_go/identity-service/internal/model"
)

type IdentityRepository interface {
	FindByEmail(ctx context.Context, email string) (*model.User, error)
	CreateEmailUser(ctx context.Context, name, email, password string) (*model.User, error)
	GetUserRoles(ctx context.Context, userID string) ([]string, error)
	Ping(ctx context.Context) error
}
