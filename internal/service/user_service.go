package service

import "context"

type IUserService interface {
	GetUserByID(ctx context.Context, userID string)

	GetUsers(ctx context.Context)

	InsertUser(ctx context.Context)

	UpdateUserInfoByID(ctx context.Context, userID string)

	DeleteUserByID(ctx context.Context, userID string)
}
