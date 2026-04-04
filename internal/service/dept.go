// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	v1 "easyuse/api/dept/v1"
	"easyuse/internal/model"
	"easyuse/internal/model/entity"
)

type (
	IDeptService interface {
		// AddDept 添加部门
		AddDept(ctx context.Context, req *v1.AddDeptReq) (err error)
		// Edit 部门修改
		UpdateDept(ctx context.Context, req *v1.UpdateDeptReq) (err error)
		DeleteDept(ctx context.Context, id int64) (err error)
		FindSonByParentId(deptList []*entity.TSysDept, deptId int64) []*entity.TSysDept
		// GetListTree 部门树形菜单
		GetListTree(pid int64, list []*entity.TSysDept) (deptTree []*model.SysDeptTreeRes)
		// GetByDeptId 通过部门id获取部门信息
		GetByDeptId(ctx context.Context, deptId int64) (dept *entity.TSysDept, err error)
		GetFromCache(ctx context.Context) (list []*entity.TSysDept, err error)
		GetList(ctx context.Context, req *v1.SearchDeptReq) (list []*entity.TSysDept, err error)
	}
)

var (
	localDeptService IDeptService
)

func DeptService() IDeptService {
	if localDeptService == nil {
		panic("implement not found for interface IDeptService, forgot register?")
	}
	return localDeptService
}

func RegisterDeptService(i IDeptService) {
	localDeptService = i
}
