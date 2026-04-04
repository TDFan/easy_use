// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// TSysLoginLog is the golang structure of table t_sys_login_log for DAO operations like Where/Data.
type TSysLoginLog struct {
	g.Meta        `orm:"table:t_sys_login_log, do:true"`
	InfoId        any         // 访问ID
	LoginName     any         // 登录账号
	Ipaddr        any         // 登录IP地址
	LoginLocation any         // 登录地点
	Browser       any         // 浏览器类型
	Os            any         // 操作系统
	Status        any         // 登录状态（0成功 1失败）
	Msg           any         // 提示消息
	LoginTime     *gtime.Time // 登录时间
	Module        any         // 登录模块
}
