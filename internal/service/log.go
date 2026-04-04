// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	v1 "easyuse/api/log/v1"
	"easyuse/internal/model"

	"github.com/gogf/gf/v2/net/ghttp"
)

type (
	ILoginLogService interface {
		Invoke(ctx context.Context, data *model.LoginLogParams)
		List(ctx context.Context, req *v1.LoginLogSearchReq) (res *v1.LoginLogSearchRes, err error)
		DeleteLoginLogByIds(ctx context.Context, ids []int) (err error)
		ClearLoginLog(ctx context.Context) (err error)
		LoginLog(ctx context.Context, params *model.LoginLogParams)
	}
	IOperateLogService interface {
		// OperationLog 操作日志写入
		OperationLog(r *ghttp.Request)
		Invoke(ctx context.Context, data *model.SysOperLogAdd)
		List(ctx context.Context, req *v1.SysOperLogSearchReq) (listRes *v1.SysOperLogSearchRes, err error)
		GetByOperId(ctx context.Context, operId uint64) (res *model.SysOperLogInfoRes, err error)
		DeleteByIds(ctx context.Context, ids []uint64) (err error)
		ClearLog(ctx context.Context) (err error)
	}
)

var (
	localLoginLogService   ILoginLogService
	localOperateLogService IOperateLogService
)

func LoginLogService() ILoginLogService {
	if localLoginLogService == nil {
		panic("implement not found for interface ILoginLogService, forgot register?")
	}
	return localLoginLogService
}

func RegisterLoginLogService(i ILoginLogService) {
	localLoginLogService = i
}

func OperateLogService() IOperateLogService {
	if localOperateLogService == nil {
		panic("implement not found for interface IOperateLogService, forgot register?")
	}
	return localOperateLogService
}

func RegisterOperateLogService(i IOperateLogService) {
	localOperateLogService = i
}
