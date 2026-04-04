package user

import (
	"context"
	"easyuse/internal/service"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"easyuse/api/user/v1"
)

func (c *ControllerV1) UserEdit(ctx context.Context, req *v1.UserEditReq) (res *v1.UserEditRes, err error) {
	err = service.UserService().UpdateUserInfoByID(ctx, req)
	if err != nil {
		return nil, gerror.NewCode(gcode.CodeOperationFailed)
	}
	return nil, gerror.NewCode(gcode.CodeOK)
}
