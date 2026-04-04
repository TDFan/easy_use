package user

import (
	"context"
	"easyuse/internal/model"
	"easyuse/internal/service"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"easyuse/api/user/v1"
)

func (c *ControllerV1) UserLogin(ctx context.Context, req *v1.UserLoginReq) (res *v1.UserLoginRes, err error) {
	loginUser, err := service.UserService().GetAdminUserByUsernamePassword(ctx, req)
	if err != nil {
		return nil, err
	}

	userInfo := &model.UserInfo{
		Id:       loginUser.Id,
		UserName: loginUser.UserName,
	}

	return &v1.UserLoginRes{
		UserInfo: userInfo,
		Token:    "123456",
	}, gerror.NewCode(gcode.CodeOK)
}
