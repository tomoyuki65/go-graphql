package user

import (
	"context"

	model "go-graphql/internal/domain/user"
)

type UserClient interface {
	FindByUID(ctx context.Context, uid string) (*model.User, error)
}
