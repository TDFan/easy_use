// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// TSysRolePermission is the golang structure of table t_sys_role_permission for DAO operations like Where/Data.
type TSysRolePermission struct {
	g.Meta       `orm:"table:t_sys_role_permission, do:true"`
	Id           any         // 主键ID
	RoleId       any         // 角色ID
	PermissionId any         // 权限ID
	CreatedBy    any         // 创建人
	CreatedTime  *gtime.Time // 创建时间
}
