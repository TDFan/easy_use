package v1

import (
	"easyuse/internal/model"

	"github.com/gogf/gf/v2/frame/g"
)

// AddUserReq 添加用户参数
type AddUserReq struct {
	g.Meta `path:"/api/user/add" tags:"用户管理" method:"post" summary:"添加用户"`
	*SetUserReq
	UserName string `p:"userName" v:"required#用户账号不能为空"`
	Password string `p:"password" v:"required|password#密码不能为空|密码以字母开头，只能包含字母、数字和下划线，长度在6~18之间"`
	UserSalt string
}

type AddUserRes struct {
}

type SetUserReq struct {
	DeptId   uint64  `p:"deptId" v:"required#用户部门不能为空"` //所属部门
	Email    string  `p:"email" v:"email#邮箱格式错误"`       //邮箱
	NickName string  `p:"nickName" v:"required#用户昵称不能为空"`
	Mobile   string  `p:"mobile" v:"required|phone#手机号不能为空|手机号格式错误"`
	PostIds  []int64 `p:"postIds"`
	Remark   string  `p:"remark"`
	RoleIds  []int64 `p:"roleIds"`
	Sex      int     `p:"sex"`
	Status   uint    `p:"status"`
	IsAdmin  int     `p:"isAdmin"` // 是否后台管理员 1 是  0   否
}

type UserLoginReq struct {
	g.Meta   `path:"/api/login" tags:"登录" method:"post" summary:"用户登录"`
	Username string `p:"username" v:"required#用户名不能为空"`
	Password string `p:"password" v:"required#密码不能为空"`
	//VerifyCode string `p:"verifyCode" v:"required#验证码不能为空"`
	VerifyKey string `p:"verifyKey"`
}

type UserLoginRes struct {
	g.Meta   `mime:"application/json"`
	UserInfo *model.UserInfo `json:"userInfo"`
	Token    string          `json:"jwt"`
	//MenuList    []*model.UserMenus  `json:"menuList"`
	Permissions []string `json:"permissions"`
}

type UserResetPwdReq struct {
	g.Meta   `path:"/api/user/resetPwd" tags:"用户管理" method:"put" summary:"重置用户密码"`
	Id       uint64 `p:"userId" v:"required#用户id不能为空"`
	Password string `p:"password" v:"required|password#密码不能为空|密码以字母开头，只能包含字母、数字和下划线，长度在6~18之间"`
}
type UserResetPwdRes struct {
}

type UserStatusReq struct {
	g.Meta     `path:"/api/user/setStatus" tags:"用户管理" method:"put" summary:"设置用户状态"`
	Id         uint64 `p:"userId" v:"required#用户id不能为空"`
	UserStatus uint   `p:"status" v:"required#用户状态不能为空"`
}
type UserStatusRes struct {
}

type UserEditReq struct {
	g.Meta `path:"/api/user/edit" tags:"用户管理" method:"put" summary:"修改用户"`
	*SetUserReq
	UserId uint64 `p:"userId" v:"required#用户id不能为空"`
}

type UserEditRes struct {
}

type UserListReq struct {
	g.Meta `path:"/api/user/list" tags:"用户管理" method:"get" summary:"获取用户列表"`
}
type UserListRes struct {
	Users []*model.UserInfo `json:"deptList"`
}
