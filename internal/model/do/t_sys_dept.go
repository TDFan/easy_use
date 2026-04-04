// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// TSysDept is the golang structure of table t_sys_dept for DAO operations like Where/Data.
type TSysDept struct {
	g.Meta      `orm:"table:t_sys_dept, do:true"`
	Id          any         // 部门ID
	ParentId    any         // 父部门ID（0表示顶级部门）
	Ancestors   any         // 祖级列表（如：0,100,200）
	DeptCode    any         // 部门编码（唯一标识）
	DeptName    any         // 部门名称
	DeptType    any         // 部门类型：1-公司，2-事业部，3-部门，4-小组
	LeaderId    any         // 负责人ID（关联sys_user表）
	LeaderName  any         // 负责人姓名（冗余字段，便于查询）
	Phone       any         // 联系电话
	Email       any         // 邮箱
	Address     any         // 办公地址
	SortOrder   any         // 排序序号
	Status      any         // 状态：0-禁用，1-启用
	Remark      any         // 备注
	CreatedBy   any         // 创建人
	CreatedTime *gtime.Time // 创建时间
	UpdatedBy   any         // 更新人
	UpdatedTime *gtime.Time // 更新时间
	Deleted     any         // 逻辑删除：0-未删除，1-已删除
}
