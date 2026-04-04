package log

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"easyuse/api/log/v1"
)

func (c *ControllerV1) LoginLogSearch(ctx context.Context, req *v1.LoginLogSearchReq) (res *v1.LoginLogSearchRes, err error) {
	//service.LoginLogService().LoginLog(ctx, req)
	return nil, gerror.NewCode(gcode.CodeOK)
}
