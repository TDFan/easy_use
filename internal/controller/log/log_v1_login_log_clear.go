package log

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"easyuse/api/log/v1"
)

func (c *ControllerV1) LoginLogClear(ctx context.Context, req *v1.LoginLogClearReq) (res *v1.LoginLogClearRes, err error) {
	return nil, gerror.NewCode(gcode.CodeOK)
}
