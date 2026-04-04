// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// TSysDeptDao is the data access object for the table t_sys_dept.
type TSysDeptDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  TSysDeptColumns    // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// TSysDeptColumns defines and stores column names for the table t_sys_dept.
type TSysDeptColumns struct {
	Id          string // 部门ID
	ParentId    string // 父部门ID（0表示顶级部门）
	Ancestors   string // 祖级列表（如：0,100,200）
	DeptCode    string // 部门编码（唯一标识）
	DeptName    string // 部门名称
	DeptType    string // 部门类型：1-公司，2-事业部，3-部门，4-小组
	LeaderId    string // 负责人ID（关联sys_user表）
	LeaderName  string // 负责人姓名（冗余字段，便于查询）
	Phone       string // 联系电话
	Email       string // 邮箱
	Address     string // 办公地址
	SortOrder   string // 排序序号
	Status      string // 状态：0-禁用，1-启用
	Remark      string // 备注
	CreatedBy   string // 创建人
	CreatedTime string // 创建时间
	UpdatedBy   string // 更新人
	UpdatedTime string // 更新时间
	Deleted     string // 逻辑删除：0-未删除，1-已删除
}

// tSysDeptColumns holds the columns for the table t_sys_dept.
var tSysDeptColumns = TSysDeptColumns{
	Id:          "id",
	ParentId:    "parent_id",
	Ancestors:   "ancestors",
	DeptCode:    "dept_code",
	DeptName:    "dept_name",
	DeptType:    "dept_type",
	LeaderId:    "leader_id",
	LeaderName:  "leader_name",
	Phone:       "phone",
	Email:       "email",
	Address:     "address",
	SortOrder:   "sort_order",
	Status:      "status",
	Remark:      "remark",
	CreatedBy:   "created_by",
	CreatedTime: "created_time",
	UpdatedBy:   "updated_by",
	UpdatedTime: "updated_time",
	Deleted:     "deleted",
}

// NewTSysDeptDao creates and returns a new DAO object for table data access.
func NewTSysDeptDao(handlers ...gdb.ModelHandler) *TSysDeptDao {
	return &TSysDeptDao{
		group:    "default",
		table:    "t_sys_dept",
		columns:  tSysDeptColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *TSysDeptDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *TSysDeptDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *TSysDeptDao) Columns() TSysDeptColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *TSysDeptDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *TSysDeptDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rolls back the transaction and returns the error if function f returns a non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note: Do not commit or roll back the transaction in function f,
// as it is automatically handled by this function.
func (dao *TSysDeptDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
