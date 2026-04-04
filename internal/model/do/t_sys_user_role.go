// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// TSysUserRole is the golang structure of table t_sys_user_role for DAO operations like Where/Data.
type TSysUserRole struct {
	g.Meta      `orm:"table:t_sys_user_role, do:true"`
	Id          any         // 主键ID
	UserId      any         // 用户ID
	RoleId      any         // 角色ID
	CreatedBy   any         // 创建人
	CreatedTime *gtime.Time // 创建时间
}
