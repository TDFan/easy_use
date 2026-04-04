// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// TSysRolePermissionDao is the data access object for the table t_sys_role_permission.
type TSysRolePermissionDao struct {
	table    string                    // table is the underlying table name of the DAO.
	group    string                    // group is the database configuration group name of the current DAO.
	columns  TSysRolePermissionColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler        // handlers for customized model modification.
}

// TSysRolePermissionColumns defines and stores column names for the table t_sys_role_permission.
type TSysRolePermissionColumns struct {
	Id           string // 主键ID
	RoleId       string // 角色ID
	PermissionId string // 权限ID
	CreatedBy    string // 创建人
	CreatedTime  string // 创建时间
}

// tSysRolePermissionColumns holds the columns for the table t_sys_role_permission.
var tSysRolePermissionColumns = TSysRolePermissionColumns{
	Id:           "id",
	RoleId:       "role_id",
	PermissionId: "permission_id",
	CreatedBy:    "created_by",
	CreatedTime:  "created_time",
}

// NewTSysRolePermissionDao creates and returns a new DAO object for table data access.
func NewTSysRolePermissionDao(handlers ...gdb.ModelHandler) *TSysRolePermissionDao {
	return &TSysRolePermissionDao{
		group:    "default",
		table:    "t_sys_role_permission",
		columns:  tSysRolePermissionColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *TSysRolePermissionDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *TSysRolePermissionDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *TSysRolePermissionDao) Columns() TSysRolePermissionColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *TSysRolePermissionDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *TSysRolePermissionDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *TSysRolePermissionDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
