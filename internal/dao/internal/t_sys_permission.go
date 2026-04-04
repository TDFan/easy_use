// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// TSysPermissionDao is the data access object for the table t_sys_permission.
type TSysPermissionDao struct {
	table    string                // table is the underlying table name of the DAO.
	group    string                // group is the database configuration group name of the current DAO.
	columns  TSysPermissionColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler    // handlers for customized model modification.
}

// TSysPermissionColumns defines and stores column names for the table t_sys_permission.
type TSysPermissionColumns struct {
	Id             string // 权限ID
	ParentId       string // 父权限ID（用于树形结构）
	PermissionCode string // 权限编码（如：user:add, user:query）
	PermissionName string // 权限名称（如：新增用户，查询用户）
	PermissionType string // 权限类型：1-菜单，2-按钮，3-API接口
	Url            string // 菜单路径或API接口URL
	Method         string // 请求方法：GET,POST,PUT,DELETE（API权限时使用）
	Icon           string // 菜单图标
	SortOrder      string // 排序序号
	Status         string // 状态：0-禁用，1-启用
	Remark         string // 备注
	CreatedBy      string // 创建人
	CreatedTime    string // 创建时间
	UpdatedBy      string // 更新人
	UpdatedTime    string // 更新时间
	Deleted        string // 逻辑删除：0-未删除，1-已删除
}

// tSysPermissionColumns holds the columns for the table t_sys_permission.
var tSysPermissionColumns = TSysPermissionColumns{
	Id:             "id",
	ParentId:       "parent_id",
	PermissionCode: "permission_code",
	PermissionName: "permission_name",
	PermissionType: "permission_type",
	Url:            "url",
	Method:         "method",
	Icon:           "icon",
	SortOrder:      "sort_order",
	Status:         "status",
	Remark:         "remark",
	CreatedBy:      "created_by",
	CreatedTime:    "created_time",
	UpdatedBy:      "updated_by",
	UpdatedTime:    "updated_time",
	Deleted:        "deleted",
}

// NewTSysPermissionDao creates and returns a new DAO object for table data access.
func NewTSysPermissionDao(handlers ...gdb.ModelHandler) *TSysPermissionDao {
	return &TSysPermissionDao{
		group:    "default",
		table:    "t_sys_permission",
		columns:  tSysPermissionColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *TSysPermissionDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *TSysPermissionDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *TSysPermissionDao) Columns() TSysPermissionColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *TSysPermissionDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *TSysPermissionDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *TSysPermissionDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
