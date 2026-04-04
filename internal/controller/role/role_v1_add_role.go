package role

import (
	"context"
	"easyuse/internal/service"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"easyuse/api/role/v1"
)

func (c *ControllerV1) AddRole(ctx context.Context, req *v1.AddRoleReq) (res *v1.AddRoleRes, err error) {
	err = service.RoleService().AddRole(ctx, req)
	if err != nil {
		return nil, err
	}
	return nil, gerror.NewCode(gcode.CodeOK)
}
