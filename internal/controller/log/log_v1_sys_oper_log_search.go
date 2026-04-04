package log

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"easyuse/api/log/v1"
)

func (c *ControllerV1) SysOperLogSearch(ctx context.Context, req *v1.SysOperLogSearchReq) (res *v1.SysOperLogSearchRes, err error) {
	//service.OperateLog()
	return nil, gerror.NewCode(gcode.CodeOK)
}
