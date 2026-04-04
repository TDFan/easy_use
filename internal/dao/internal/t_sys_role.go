// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// TSysRoleDao is the data access object for the table t_sys_role.
type TSysRoleDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  TSysRoleColumns    // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// TSysRoleColumns defines and stores column names for the table t_sys_role.
type TSysRoleColumns struct {
	Id          string // 角色ID
	RoleCode    string // 角色编码（如：ADMIN, MANAGER）
	RoleName    string // 角色名称（如：管理员，部门经理）
	RoleLevel   string // 角色级别（数值越小级别越高）
	Status      string // 状态：0-禁用，1-启用
	Remark      string // 备注
	CreatedBy   string // 创建人
	CreatedTime string // 创建时间
	UpdatedBy   string // 更新人
	UpdatedTime string // 更新时间
	Deleted     string // 逻辑删除：0-未删除，1-已删除
}

// tSysRoleColumns holds the columns for the table t_sys_role.
var tSysRoleColumns = TSysRoleColumns{
	Id:          "id",
	RoleCode:    "role_code",
	RoleName:    "role_name",
	RoleLevel:   "role_level",
	Status:      "status",
	Remark:      "remark",
	CreatedBy:   "created_by",
	CreatedTime: "created_time",
	UpdatedBy:   "updated_by",
	UpdatedTime: "updated_time",
	Deleted:     "deleted",
}

// NewTSysRoleDao creates and returns a new DAO object for table data access.
func NewTSysRoleDao(handlers ...gdb.ModelHandler) *TSysRoleDao {
	return &TSysRoleDao{
		group:    "default",
		table:    "t_sys_role",
		columns:  tSysRoleColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *TSysRoleDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *TSysRoleDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *TSysRoleDao) Columns() TSysRoleColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *TSysRoleDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *TSysRoleDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *TSysRoleDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
