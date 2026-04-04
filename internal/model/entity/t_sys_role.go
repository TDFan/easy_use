// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// TSysRole is the golang structure for table t_sys_role.
type TSysRole struct {
	Id          int64       `json:"id"          orm:"id"           description:"角色ID"`                   // 角色ID
	RoleCode    string      `json:"roleCode"    orm:"role_code"    description:"角色编码（如：ADMIN, MANAGER）"` // 角色编码（如：ADMIN, MANAGER）
	RoleName    string      `json:"roleName"    orm:"role_name"    description:"角色名称（如：管理员，部门经理）"`       // 角色名称（如：管理员，部门经理）
	RoleLevel   int         `json:"roleLevel"   orm:"role_level"   description:"角色级别（数值越小级别越高）"`         // 角色级别（数值越小级别越高）
	Status      int         `json:"status"      orm:"status"       description:"状态：0-禁用，1-启用"`           // 状态：0-禁用，1-启用
	Remark      string      `json:"remark"      orm:"remark"       description:"备注"`                     // 备注
	CreatedBy   string      `json:"createdBy"   orm:"created_by"   description:"创建人"`                    // 创建人
	CreatedTime *gtime.Time `json:"createdTime" orm:"created_time" description:"创建时间"`                   // 创建时间
	UpdatedBy   string      `json:"updatedBy"   orm:"updated_by"   description:"更新人"`                    // 更新人
	UpdatedTime *gtime.Time `json:"updatedTime" orm:"updated_time" description:"更新时间"`                   // 更新时间
	Deleted     int         `json:"deleted"     orm:"deleted"      description:"逻辑删除：0-未删除，1-已删除"`       // 逻辑删除：0-未删除，1-已删除
}
