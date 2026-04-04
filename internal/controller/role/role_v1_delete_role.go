package role

import (
	"context"
	"easyuse/internal/service"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"easyuse/api/role/v1"
)

func (c *ControllerV1) DeleteRole(ctx context.Context, req *v1.DeleteRoleReq) (res *v1.DeleteRoleRes, err error) {
	err = service.RoleService().DeleteByIds(ctx, req.Ids)
	if err != nil {
		return nil, err
	}
	return nil, gerror.NewCode(gcode.CodeOK)
}
