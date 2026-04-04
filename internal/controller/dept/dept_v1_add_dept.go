package dept

import (
	"context"
	"easyuse/internal/service"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"easyuse/api/dept/v1"
)

func (c *ControllerV1) AddDept(ctx context.Context, req *v1.AddDeptReq) (res *v1.AddDeptRes, err error) {
	err = service.DeptService().AddDept(ctx, req)
	if err != nil {
		return nil, err
	}
	return nil, gerror.NewCode(gcode.CodeOK)
}
