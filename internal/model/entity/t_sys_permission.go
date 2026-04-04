// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// TSysPermission is the golang structure for table t_sys_permission.
type TSysPermission struct {
	Id             int64       `json:"id"             orm:"id"              description:"权限ID"`                               // 权限ID
	ParentId       int64       `json:"parentId"       orm:"parent_id"       description:"父权限ID（用于树形结构）"`                      // 父权限ID（用于树形结构）
	PermissionCode string      `json:"permissionCode" orm:"permission_code" description:"权限编码（如：user:add, user:query）"`       // 权限编码（如：user:add, user:query）
	PermissionName string      `json:"permissionName" orm:"permission_name" description:"权限名称（如：新增用户，查询用户）"`                  // 权限名称（如：新增用户，查询用户）
	PermissionType int         `json:"permissionType" orm:"permission_type" description:"权限类型：1-菜单，2-按钮，3-API接口"`             // 权限类型：1-菜单，2-按钮，3-API接口
	Url            string      `json:"url"            orm:"url"             description:"菜单路径或API接口URL"`                      // 菜单路径或API接口URL
	Method         string      `json:"method"         orm:"method"          description:"请求方法：GET,POST,PUT,DELETE（API权限时使用）"` // 请求方法：GET,POST,PUT,DELETE（API权限时使用）
	Icon           string      `json:"icon"           orm:"icon"            description:"菜单图标"`                               // 菜单图标
	SortOrder      int         `json:"sortOrder"      orm:"sort_order"      description:"排序序号"`                               // 排序序号
	Status         int         `json:"status"         orm:"status"          description:"状态：0-禁用，1-启用"`                       // 状态：0-禁用，1-启用
	Remark         string      `json:"remark"         orm:"remark"          description:"备注"`                                 // 备注
	CreatedBy      string      `json:"createdBy"      orm:"created_by"      description:"创建人"`                                // 创建人
	CreatedTime    *gtime.Time `json:"createdTime"    orm:"created_time"    description:"创建时间"`                               // 创建时间
	UpdatedBy      string      `json:"updatedBy"      orm:"updated_by"      description:"更新人"`                                // 更新人
	UpdatedTime    *gtime.Time `json:"updatedTime"    orm:"updated_time"    description:"更新时间"`                               // 更新时间
	Deleted        int         `json:"deleted"        orm:"deleted"         description:"逻辑删除：0-未删除，1-已删除"`                   // 逻辑删除：0-未删除，1-已删除
}
