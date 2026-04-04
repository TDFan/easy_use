// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// TSysRolePermission is the golang structure for table t_sys_role_permission.
type TSysRolePermission struct {
	Id           int64       `json:"id"           orm:"id"            description:"主键ID"` // 主键ID
	RoleId       int64       `json:"roleId"       orm:"role_id"       description:"角色ID"` // 角色ID
	PermissionId int64       `json:"permissionId" orm:"permission_id" description:"权限ID"` // 权限ID
	CreatedBy    string      `json:"createdBy"    orm:"created_by"    description:"创建人"`  // 创建人
	CreatedTime  *gtime.Time `json:"createdTime"  orm:"created_time"  description:"创建时间"` // 创建时间
}
