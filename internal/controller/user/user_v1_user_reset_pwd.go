package user

import (
	"context"
	"easyuse/internal/service"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"easyuse/api/user/v1"
)

func (c *ControllerV1) UserResetPwd(ctx context.Context, req *v1.UserResetPwdReq) (res *v1.UserResetPwdRes, err error) {
	err = service.UserService().ResetUserPwd(ctx, req)
	if err != nil {
		return nil, err
	}
	return nil, gerror.NewCode(gcode.CodeOK)
}
