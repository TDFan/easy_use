package dept

import (
	"context"
	"easyuse/internal/service"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"easyuse/api/dept/v1"
)

func (c *ControllerV1) DeleteDept(ctx context.Context, req *v1.DeleteDeptReq) (res *v1.DeleteDeptRes, err error) {
	err = service.DeptService().DeleteDept(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return nil, gerror.NewCode(gcode.CodeOK)
}
