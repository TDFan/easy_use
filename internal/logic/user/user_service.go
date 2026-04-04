package logic

import (
	"context"
	"easyuse/api/user/v1"
	"easyuse/internal/dao"
	"easyuse/internal/model"
	"easyuse/internal/model/do"
	"easyuse/internal/model/entity"
	"easyuse/internal/service"
	"easyuse/utility"
	"fmt"

	"github.com/gogf/gf/v2/container/gset"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	"github.com/gogf/gf/v2/util/grand"
)

func init() {
	service.RegisterUserService(New())
}

type sUserService struct{}

func New() *sUserService {
	return &sUserService{}
}

func (s *sUserService) GetUserByID(ctx context.Context, id uint64, withPwd ...bool) (userInfo *entity.TSysUser, err error) {
	err = g.Try(ctx, func(ctx context.Context) {
		if len(withPwd) > 0 && withPwd[0] {
			err = dao.TSysUser.Ctx(ctx).Where(dao.TSysUser.Columns().Id, id).Scan(&userInfo)
			return
		}
		err = dao.TSysUser.Ctx(ctx).Where(dao.TSysUser.Columns().Id, id).FieldsEx(dao.TSysUser.Columns().UserPassword, dao.TSysUser.Columns().UserSalt).Scan(&userInfo)
	})
	return
}

func (s *sUserService) GetUsers(ctx context.Context, ids []int) (users []*model.UserInfo, err error) {
	if len(ids) == 0 {
		err = g.Try(ctx, func(ctx context.Context) {
			err = dao.TSysUser.Ctx(ctx).Order(dao.TSysUser.Columns().Id + " ASC").Scan(&users)
		})
		return
	}
	idsSet := gset.NewIntSetFrom(ids).Slice()
	err = g.Try(ctx, func(ctx context.Context) {
		err = dao.TSysUser.Ctx(ctx).Where(dao.TSysUser.Columns().Id+" in(?)", idsSet).
			Order(dao.TSysUser.Columns().Id + " ASC").Scan(&users)
	})
	return
}

func (s *sUserService) GetUserByName(ctx context.Context, userName string) (loginUserInfo *entity.TSysUser, err error) {
	err = g.Try(ctx, func(ctx context.Context) {
		loginUserInfo = new(entity.TSysUser)
		err = dao.TSysUser.Ctx(ctx).Fields(s).Where(dao.TSysUser.Columns().UserName, userName).Scan(loginUserInfo)
	})
	return
}

func (s *sUserService) AddUser(ctx context.Context, req *v1.AddUserReq) error {
	exists := s.UserExists(ctx, req.UserName)
	if exists {
		utility.NewCode(69, "用户已存在...")
	}

	req.UserSalt = grand.S(10)
	req.Password = utility.EncryptPassword(req.Password, req.UserSalt)
	err := g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		err := g.Try(ctx, func(ctx context.Context) {
			_, e := dao.TSysUser.Ctx(ctx).TX(tx).InsertAndGetId(do.TSysUser{
				UserName:     req.UserName,
				Mobile:       req.Mobile,
				UserNickname: req.NickName,
				UserPassword: req.Password,
				UserSalt:     req.UserSalt,
				UserStatus:   req.Status,
				UserEmail:    req.Email,
				Sex:          req.Sex,
				DeptId:       req.DeptId,
				Remark:       req.Remark,
				IsAdmin:      req.IsAdmin,
			})
			//utility.ErrIsNil(ctx, e, "添加用户失败")
			//e = s.addUserRole(ctx, req.RoleIds, userId)
			//utility.ErrIsNil(ctx, e, "设置用户权限失败")
			//e = s.AddUserPost(ctx, tx, req.PostIds, userId)
			utility.ErrIsNil(ctx, e)
		})
		return err
	})
	return err
}

// TODO  权限
func (s *sUserService) UpdateUserInfoByID(ctx context.Context, req *v1.UserEditReq) (err error) {
	exists := s.UserExists(ctx, "", req.UserId)
	if exists != true {
		utility.NewCode(70, "用户不存在...")
	}
	if err != nil {
		return
	}
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		err = g.Try(ctx, func(ctx context.Context) {
			_, err = dao.TSysUser.Ctx(ctx).TX(tx).WherePri(req.UserId).Update(do.TSysUser{
				Mobile:       req.Mobile,
				UserNickname: req.NickName,
				UserStatus:   req.Status,
				UserEmail:    req.Email,
				Sex:          req.Sex,
				DeptId:       req.DeptId,
				Remark:       req.Remark,
				IsAdmin:      req.IsAdmin,
			})
			//liberr.ErrIsNil(ctx, err, "修改用户信息失败")
			////设置用户所属角色信息
			//err = s.EditUserRole(ctx, req.RoleIds, req.UserId)
			//liberr.ErrIsNil(ctx, err, "设置用户权限失败")
			//err = s.AddUserPost(ctx, tx, req.PostIds, req.UserId)
			//liberr.ErrIsNil(ctx, err)
		})
		return err
	})
	return
}

func (s *sUserService) DeleteUserByID(ctx context.Context, ids []int) (err error) {
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		err = g.Try(ctx, func(ctx context.Context) {
			_, err = dao.TSysUser.Ctx(ctx).TX(tx).Where(dao.TSysUser.Columns().Id+" in(?)", ids).Delete()
			utility.ErrIsNil(ctx, err, "删除用户失败")
			//删除对应权限
			//enforcer, e := commonService.CasbinEnforcer()
			//liberr.ErrIsNil(ctx, e)
			//for _, v := range ids {
			//	enforcer.RemoveFilteredGroupingPolicy(0, fmt.Sprintf("%s%d", s.casBinUserPrefix, v))
			//}
			//删除用户对应的岗位
			//_, err = dao.SysUserPost.Ctx(ctx).TX(tx).Delete(dao.SysUserPost.Columns().UserId+" in (?)", ids)
			//liberr.ErrIsNil(ctx, err, "删除用户的岗位失败")
		})
		return err
	})
	return
}

func (s *sUserService) GetAdminUserByUsernamePassword(ctx context.Context, req *v1.UserLoginReq) (tSysUserInfo *entity.TSysUser, err error) {
	err = g.Try(ctx, func(ctx context.Context) {
		exists := s.UserExists(ctx, req.Username)
		if exists != true {
			utility.ErrIsNil(ctx, gerror.New("账号不存在"))
		}
		tSysUserInfo, err = s.GetUserByName(ctx, req.Username)
		utility.ErrIsNil(ctx, err)
		//验证密码
		if utility.EncryptPassword(req.Password, tSysUserInfo.UserSalt) != tSysUserInfo.UserPassword {
			utility.ErrIsNil(ctx, gerror.New("输入密码错误"))
		}
		//账号状态
		if tSysUserInfo.UserStatus == 0 {
			utility.ErrIsNil(ctx, gerror.New("账号已被冻结"))
		}
	})
	return
}

func (s *sUserService) UserExists(ctx context.Context, userName string, id ...uint64) bool {
	user := &entity.TSysUser{}
	m := dao.TSysUser.Ctx(ctx)
	if len(id) > 0 {
		m = m.Where(dao.TSysUser.Columns().Id+" = ?", id[0])
	} else {
		m = m.Where(fmt.Sprintf("%s=?",
			dao.TSysUser.Columns().UserName),
			userName)
	}
	_ = m.Limit(1).Scan(&user)
	if user.Id != 0 {
		return true
	}
	return false
}

func (s *sUserService) ResetUserPwd(ctx context.Context, req *v1.UserResetPwdReq) (err error) {
	exists := s.UserExists(ctx, "", req.Id)
	if exists != true {
		return utility.NewCode(70, "用户不存在")
	}
	salt := grand.S(10)
	password := utility.EncryptPassword(req.Password, salt)
	err = g.Try(ctx, func(ctx context.Context) {
		_, err = dao.TSysUser.Ctx(ctx).WherePri(req.Id).Update(g.Map{
			dao.TSysUser.Columns().UserSalt:     salt,
			dao.TSysUser.Columns().UserPassword: password,
		})
	})
	return
}

func (s *sUserService) UpdateUserStatus(ctx context.Context, req *v1.UserStatusReq) (err error) {
	exists := s.UserExists(ctx, "", req.Id)
	if !exists {
		return utility.NewCode(70, "用户不存在...")
	}
	err = g.Try(ctx, func(ctx context.Context) {
		_, err = dao.TSysUser.Ctx(ctx).WherePri(req.Id).Update(do.TSysUser{UserStatus: req.UserStatus})
		utility.ErrIsNil(ctx, err, "设置用户状态失败")
	})
	return
}
