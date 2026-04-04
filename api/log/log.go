// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package log

import (
	"context"

	"easyuse/api/log/v1"
)

type ILogV1 interface {
	LoginLogSearch(ctx context.Context, req *v1.LoginLogSearchReq) (res *v1.LoginLogSearchRes, err error)
	LoginLogDel(ctx context.Context, req *v1.LoginLogDelReq) (res *v1.LoginLogDelRes, err error)
	LoginLogClear(ctx context.Context, req *v1.LoginLogClearReq) (res *v1.LoginLogClearRes, err error)
	SysOperLogSearch(ctx context.Context, req *v1.SysOperLogSearchReq) (res *v1.SysOperLogSearchRes, err error)
	SysOperLogGet(ctx context.Context, req *v1.SysOperLogGetReq) (res *v1.SysOperLogGetRes, err error)
	SysOperLogDelete(ctx context.Context, req *v1.SysOperLogDeleteReq) (res *v1.SysOperLogDeleteRes, err error)
	SysOperLogClear(ctx context.Context, req *v1.SysOperLogClearReq) (res *v1.SysOperLogClearRes, err error)
}
