package graph

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require here.

import (
	"go-graphql/internal/client/user"
	"go-graphql/internal/logger"
)

type Resolver struct {
	Logger     logger.Logger
	UserClient user.UserClient
}
