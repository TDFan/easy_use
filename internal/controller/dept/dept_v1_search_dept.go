package dept

import (
	"context"
	"easyuse/internal/service"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"easyuse/api/dept/v1"
)

func (c *ControllerV1) SearchDept(ctx context.Context, req *v1.SearchDeptReq) (res *v1.SearchDeptRes, err error) {
	service.DeptService()
	return nil, gerror.NewCode(gcode.CodeOK)
}
