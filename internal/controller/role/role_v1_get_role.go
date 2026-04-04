package role

import (
	"context"
	"easyuse/internal/service"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"easyuse/api/role/v1"
)

func (c *ControllerV1) GetRole(ctx context.Context, req *v1.GetRoleReq) (res *v1.GetRoleRes, err error) {
	service.RoleService()

	return nil, gerror.NewCode(gcode.CodeOK)
}
