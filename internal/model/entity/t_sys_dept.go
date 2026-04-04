// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// TSysDept is the golang structure for table t_sys_dept.
type TSysDept struct {
	Id          int64       `json:"id"          orm:"id"           description:"部门ID"`                      // 部门ID
	ParentId    int64       `json:"parentId"    orm:"parent_id"    description:"父部门ID（0表示顶级部门）"`            // 父部门ID（0表示顶级部门）
	Ancestors   string      `json:"ancestors"   orm:"ancestors"    description:"祖级列表（如：0,100,200）"`         // 祖级列表（如：0,100,200）
	DeptCode    string      `json:"deptCode"    orm:"dept_code"    description:"部门编码（唯一标识）"`                // 部门编码（唯一标识）
	DeptName    string      `json:"deptName"    orm:"dept_name"    description:"部门名称"`                      // 部门名称
	DeptType    int         `json:"deptType"    orm:"dept_type"    description:"部门类型：1-公司，2-事业部，3-部门，4-小组"` // 部门类型：1-公司，2-事业部，3-部门，4-小组
	LeaderId    int64       `json:"leaderId"    orm:"leader_id"    description:"负责人ID（关联sys_user表）"`        // 负责人ID（关联sys_user表）
	LeaderName  string      `json:"leaderName"  orm:"leader_name"  description:"负责人姓名（冗余字段，便于查询）"`          // 负责人姓名（冗余字段，便于查询）
	Phone       string      `json:"phone"       orm:"phone"        description:"联系电话"`                      // 联系电话
	Email       string      `json:"email"       orm:"email"        description:"邮箱"`                        // 邮箱
	Address     string      `json:"address"     orm:"address"      description:"办公地址"`                      // 办公地址
	SortOrder   int         `json:"sortOrder"   orm:"sort_order"   description:"排序序号"`                      // 排序序号
	Status      int         `json:"status"      orm:"status"       description:"状态：0-禁用，1-启用"`              // 状态：0-禁用，1-启用
	Remark      string      `json:"remark"      orm:"remark"       description:"备注"`                        // 备注
	CreatedBy   string      `json:"createdBy"   orm:"created_by"   description:"创建人"`                       // 创建人
	CreatedTime *gtime.Time `json:"createdTime" orm:"created_time" description:"创建时间"`                      // 创建时间
	UpdatedBy   string      `json:"updatedBy"   orm:"updated_by"   description:"更新人"`                       // 更新人
	UpdatedTime *gtime.Time `json:"updatedTime" orm:"updated_time" description:"更新时间"`                      // 更新时间
	Deleted     int         `json:"deleted"     orm:"deleted"      description:"逻辑删除：0-未删除，1-已删除"`          // 逻辑删除：0-未删除，1-已删除
}
