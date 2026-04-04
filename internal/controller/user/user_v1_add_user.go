package user

import (
	"context"
	"easyuse/internal/service"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"easyuse/api/user/v1"
)

func (c *ControllerV1) AddUser(ctx context.Context, req *v1.AddUserReq) (res *v1.AddUserRes, err error) {
	err = service.UserService().AddUser(ctx, req)
	if err != nil {
		return nil, gerror.NewCode(gcode.CodeOperationFailed)
	}
	return nil, gerror.NewCode(gcode.CodeOK)
}
