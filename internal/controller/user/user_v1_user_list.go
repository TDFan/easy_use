package user

import (
	"context"
	"easyuse/internal/service"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"easyuse/api/user/v1"
)

func (c *ControllerV1) UserList(ctx context.Context, req *v1.UserListReq) (res *v1.UserListRes, err error) {
	users, err := service.UserService().GetUsers(ctx, nil)
	if err != nil {
		return nil, err
	}
	res = &v1.UserListRes{
		Users: users,
	}
	return res, gerror.NewCode(gcode.CodeOK)
}
