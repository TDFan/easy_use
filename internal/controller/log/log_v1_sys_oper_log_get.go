package log

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"easyuse/api/log/v1"
)

func (c *ControllerV1) SysOperLogGet(ctx context.Context, req *v1.SysOperLogGetReq) (res *v1.SysOperLogGetRes, err error) {
	return nil, gerror.NewCode(gcode.CodeOK)
}
