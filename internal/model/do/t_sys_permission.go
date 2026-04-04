// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// TSysPermission is the golang structure of table t_sys_permission for DAO operations like Where/Data.
type TSysPermission struct {
	g.Meta         `orm:"table:t_sys_permission, do:true"`
	Id             any         // 权限ID
	ParentId       any         // 父权限ID（用于树形结构）
	PermissionCode any         // 权限编码（如：user:add, user:query）
	PermissionName any         // 权限名称（如：新增用户，查询用户）
	PermissionType any         // 权限类型：1-菜单，2-按钮，3-API接口
	Url            any         // 菜单路径或API接口URL
	Method         any         // 请求方法：GET,POST,PUT,DELETE（API权限时使用）
	Icon           any         // 菜单图标
	SortOrder      any         // 排序序号
	Status         any         // 状态：0-禁用，1-启用
	Remark         any         // 备注
	CreatedBy      any         // 创建人
	CreatedTime    *gtime.Time // 创建时间
	UpdatedBy      any         // 更新人
	UpdatedTime    *gtime.Time // 更新时间
	Deleted        any         // 逻辑删除：0-未删除，1-已删除
}
