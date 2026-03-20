package logic

import (
	"context"
	"easyuse/internal/dao"
	"easyuse/internal/service"
)

type UserService struct{}

func NewUserService() service.IUserService {
	return &UserService{}
}

func (user *UserService) GetUserByID(ctx context.Context, userID string) {
	//dao.TTest.Ctx(ctx).Insert()
	dao.TSysUser.Ctx(ctx).GetFieldsStr("userID", userID)
	return
}

func (user *UserService) GetUsers(ctx context.Context) {
	//dao.TTest.Ctx(ctx).Insert()
	//dao.TSysUser.Ctx(ctx).GetFieldsStr("userID", userID)
	return
}

func (user *UserService) InsertUser(ctx context.Context) {
	//dao.TTest.Ctx(ctx).Insert()
	//dao.TSysUser.Ctx(ctx).GetFieldsStr("userID", userID)
	return
}

func (user *UserService) UpdateUserInfoByID(ctx context.Context, userID string) {
	//dao.TTest.Ctx(ctx).Insert()
	dao.TSysUser.Ctx(ctx).GetFieldsStr("userID", userID)
	return
}

func (user *UserService) DeleteUserByID(ctx context.Context, userID string) {
	//dao.TTest.Ctx(ctx).Insert()
	dao.TSysUser.Ctx(ctx).GetFieldsStr("userID", userID)
	return
}
