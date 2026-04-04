// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package dept

import (
	"context"

	"easyuse/api/dept/v1"
)

type IDeptV1 interface {
	AddDept(ctx context.Context, req *v1.AddDeptReq) (res *v1.AddDeptRes, err error)
	UpdateDept(ctx context.Context, req *v1.UpdateDeptReq) (res *v1.UpdateDeptRes, err error)
	DeleteDept(ctx context.Context, req *v1.DeleteDeptReq) (res *v1.DeleteDeptRes, err error)
	DeptTreeSelect(ctx context.Context, req *v1.DeptTreeSelectReq) (res *v1.DeptTreeSelectRes, err error)
	SearchDept(ctx context.Context, req *v1.SearchDeptReq) (res *v1.SearchDeptRes, err error)
}
