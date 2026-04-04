package dept

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"easyuse/api/dept/v1"
)

func (c *ControllerV1) DeptTreeSelect(ctx context.Context, req *v1.DeptTreeSelectReq) (res *v1.DeptTreeSelectRes, err error) {
	//service.DeptService().GetListTree(ctx,req)
	return nil, gerror.NewCode(gcode.CodeOK)
}
