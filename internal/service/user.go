// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	v1 "easyuse/api/user/v1"
	"easyuse/internal/model"
	"easyuse/internal/model/entity"
)

type (
	IUserService interface {
		GetUserByID(ctx context.Context, id uint64, withPwd ...bool) (userInfo *entity.TSysUser, err error)
		GetUsers(ctx context.Context, ids []int) (users []*model.UserInfo, err error)
		GetUserByName(ctx context.Context, userName string) (loginUserInfo *entity.TSysUser, err error)
		AddUser(ctx context.Context, req *v1.AddUserReq) error
		// TODO  权限
		UpdateUserInfoByID(ctx context.Context, req *v1.UserEditReq) (err error)
		DeleteUserByID(ctx context.Context, ids []int) (err error)
		GetAdminUserByUsernamePassword(ctx context.Context, req *v1.UserLoginReq) (tSysUserInfo *entity.TSysUser, err error)
		UserExists(ctx context.Context, userName string, id ...uint64) bool
		ResetUserPwd(ctx context.Context, req *v1.UserResetPwdReq) (err error)
		UpdateUserStatus(ctx context.Context, req *v1.UserStatusReq) (err error)
	}
)

var (
	localUserService IUserService
)

func UserService() IUserService {
	if localUserService == nil {
		panic("implement not found for interface IUserService, forgot register?")
	}
	return localUserService
}

func RegisterUserService(i IUserService) {
	localUserService = i
}
