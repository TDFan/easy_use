package log

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"easyuse/api/log/v1"
)

func (c *ControllerV1) SysOperLogDelete(ctx context.Context, req *v1.SysOperLogDeleteReq) (res *v1.SysOperLogDeleteRes, err error) {
	return nil, gerror.NewCode(gcode.CodeOK)
}
