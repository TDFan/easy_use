// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	v1 "easyuse/api/role/v1"
	"easyuse/internal/model/entity"
)

type (
	IRoleService interface {
		GetRoleListSearch(ctx context.Context, req *v1.RoleListReq) (res *v1.RoleListRes, err error)
		// GetRoleList 获取角色列表
		GetRoleList(ctx context.Context) (list []*entity.TSysRole, err error)
		// AddRoleRule 添加角色权限
		AddRoleRule(ctx context.Context, ruleIds []uint, roleId int64) (err error)
		// DelRoleRule 删除角色权限
		DelRoleRule(ctx context.Context, roleId int64) (err error)
		AddRole(ctx context.Context, req *v1.AddRoleReq) (err error)
		Get(ctx context.Context, id uint) (res *entity.TSysRole, err error)
		// GetFilteredNamedPolicy 获取角色关联的菜单规则 TODO
		GetFilteredNamedPolicy(ctx context.Context, id uint) (gpSlice []int, err error)
		// EditRole 修改角色
		EditRole(ctx context.Context, req *v1.UpdateRoleReq) (err error)
		// DeleteByIds 删除角色
		DeleteByIds(ctx context.Context, ids []int64) (err error)
	}
)

var (
	localRoleService IRoleService
)

func RoleService() IRoleService {
	if localRoleService == nil {
		panic("implement not found for interface IRoleService, forgot register?")
	}
	return localRoleService
}

func RegisterRoleService(i IRoleService) {
	localRoleService = i
}
