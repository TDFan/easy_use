// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// TSysRole is the golang structure of table t_sys_role for DAO operations like Where/Data.
type TSysRole struct {
	g.Meta      `orm:"table:t_sys_role, do:true"`
	Id          any         // 角色ID
	RoleCode    any         // 角色编码（如：ADMIN, MANAGER）
	RoleName    any         // 角色名称（如：管理员，部门经理）
	RoleLevel   any         // 角色级别（数值越小级别越高）
	Status      any         // 状态：0-禁用，1-启用
	Remark      any         // 备注
	CreatedBy   any         // 创建人
	CreatedTime *gtime.Time // 创建时间
	UpdatedBy   any         // 更新人
	UpdatedTime *gtime.Time // 更新时间
	Deleted     any         // 逻辑删除：0-未删除，1-已删除
}
