// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// TSysUserRole is the golang structure for table t_sys_user_role.
type TSysUserRole struct {
	Id          int64       `json:"id"          orm:"id"           description:"主键ID"` // 主键ID
	UserId      int64       `json:"userId"      orm:"user_id"      description:"用户ID"` // 用户ID
	RoleId      int64       `json:"roleId"      orm:"role_id"      description:"角色ID"` // 角色ID
	CreatedBy   string      `json:"createdBy"   orm:"created_by"   description:"创建人"`  // 创建人
	CreatedTime *gtime.Time `json:"createdTime" orm:"created_time" description:"创建时间"` // 创建时间
}
