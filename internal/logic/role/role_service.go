package role

import (
	"context"
	"easyuse/api/role/v1"
	"easyuse/internal/consts"
	"easyuse/internal/dao"
	"easyuse/internal/model/do"
	"easyuse/internal/model/entity"
	"easyuse/internal/service"
	"easyuse/utility"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
)

func init() {
	service.RegisterRoleService(New())
}

type sRoleService struct{}

func New() *sRoleService {
	return &sRoleService{}
}

func (s *sRoleService) GetRoleListSearch(ctx context.Context, req *v1.RoleListReq) (res *v1.RoleListRes, err error) {
	res = new(v1.RoleListRes)
	g.Try(ctx, func(ctx context.Context) {
		model := dao.TSysRole.Ctx(ctx)
		if req.RoleName != "" {
			model = model.Where("name like ?", "%"+req.RoleName+"%")
		}
		if req.Status != "" {
			model = model.Where("status", gconv.Int(req.Status))
		}
		res.Total, err = model.Count()
		utility.ErrIsNil(ctx, err, "获取角色数据失败")
		if req.PageNum == 0 {
			req.PageNum = 1
		}
		res.CurrentPage = req.PageNum
		if req.PageSize == 0 {
			req.PageSize = consts.PageSize
		}
		err = model.Page(res.CurrentPage, req.PageSize).Order("id asc").Scan(&res.List)
		utility.ErrIsNil(ctx, err, "获取数据失败")
	})
	return
}

// GetRoleList 获取角色列表
func (s *sRoleService) GetRoleList(ctx context.Context) (list []*entity.TSysRole, err error) {
	cache := service.GfCache()
	//从缓存获取
	iList := cache.GetOrSetFuncLock(ctx, consts.CacheSysRole, s.getRoleListFromDb, 0, consts.CacheSysAuthTag)
	if !iList.IsEmpty() {
		err = gconv.Struct(iList, &list)
	}
	return
}

// 从数据库获取所有角色
func (s *sRoleService) getRoleListFromDb(ctx context.Context) (value interface{}, err error) {
	err = g.Try(ctx, func(ctx context.Context) {
		var v []*entity.TSysRole
		//从数据库获取
		//err = dao.TSysRole.Ctx(ctx).
		//	Order(dao.TSysRole.Columns().ListOrder + " asc," + dao.TSysRole.Columns().Id + " asc").
		//	Scan(&v)
		utility.ErrIsNil(ctx, err, "获取角色数据失败")
		value = v
	})
	return
}

// AddRoleRule 添加角色权限
func (s *sRoleService) AddRoleRule(ctx context.Context, ruleIds []uint, roleId int64) (err error) {
	err = g.Try(ctx, func(ctx context.Context) {
		//enforcer, e := service.CasbinEnforcer()
		//utility.ErrIsNil(ctx, e)
		//ruleIdsStr := gconv.Strings(ruleIds)
		//for _, v := range ruleIdsStr {
		//	_, err = enforcer.AddPolicy(gconv.String(roleId), v, "All")
		//	utility.ErrIsNil(ctx, err)
		//}
	})
	return
}

// DelRoleRule 删除角色权限
func (s *sRoleService) DelRoleRule(ctx context.Context, roleId int64) (err error) {
	err = g.Try(ctx, func(ctx context.Context) {
		//enforcer, e := service.CasbinEnforcer()
		//utility.ErrIsNil(ctx, e)
		//_, err = enforcer.RemoveFilteredPolicy(0, gconv.String(roleId))
		//utility.ErrIsNil(ctx, e)
	})
	return
}

func (s *sRoleService) AddRole(ctx context.Context, req *v1.AddRoleReq) (err error) {
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		err = g.Try(ctx, func(ctx context.Context) {
			roleId, e := dao.TSysRole.Ctx(ctx).TX(tx).InsertAndGetId(req)
			utility.ErrIsNil(ctx, e, "添加角色失败")
			//添加角色权限
			e = s.AddRoleRule(ctx, req.MenuIds, roleId)
			utility.ErrIsNil(ctx, e)
			//清除缓存
			service.GfCache().Remove(ctx, consts.CacheSysRole)
		})
		return err
	})
	return
}

func (s *sRoleService) Get(ctx context.Context, id uint) (res *entity.TSysRole, err error) {
	err = g.Try(ctx, func(ctx context.Context) {
		err = dao.TSysRole.Ctx(ctx).WherePri(id).Scan(&res)
		utility.ErrIsNil(ctx, err, "获取角色信息失败")
	})
	return
}

// GetFilteredNamedPolicy 获取角色关联的菜单规则 TODO
func (s *sRoleService) GetFilteredNamedPolicy(ctx context.Context, id uint) (gpSlice []int, err error) {
	err = g.Try(ctx, func(ctx context.Context) {
		//enforcer, e := service.CasbinEnforcer()
		//utility.ErrIsNil(ctx, e)
		//gp, _ := enforcer.GetFilteredNamedPolicy("p", 0, gconv.String(id))
		//gpSlice = make([]int, len(gp))
		//for k, v := range gp {
		//	gpSlice[k] = gconv.Int(v[1])
		//}
	})
	return
}

// EditRole 修改角色
func (s *sRoleService) EditRole(ctx context.Context, req *v1.UpdateRoleReq) (err error) {
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		err = g.Try(ctx, func(ctx context.Context) {
			_, e := dao.TSysRole.Ctx(ctx).TX(tx).WherePri(req.Id).Data(&do.TSysRole{
				Status: req.Status,
				//ListOrder: req.ListOrder,
				//Name:      req.Name,
				Remark: req.Remark,
			}).Update()
			utility.ErrIsNil(ctx, e, "修改角色失败")
			//删除角色权限
			e = s.DelRoleRule(ctx, req.Id)
			utility.ErrIsNil(ctx, e)
			//添加角色权限
			e = s.AddRoleRule(ctx, req.MenuIds, req.Id)
			utility.ErrIsNil(ctx, e)
			//清除缓存
			service.GfCache().Remove(ctx, consts.CacheSysRole)
		})
		return err
	})
	return
}

// DeleteByIds 删除角色
func (s *sRoleService) DeleteByIds(ctx context.Context, ids []int64) (err error) {
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		err = g.Try(ctx, func(ctx context.Context) {
			_, err = dao.TSysRole.Ctx(ctx).TX(tx).Where(dao.TSysRole.Columns().Id+" in(?)", ids).Delete()
			utility.ErrIsNil(ctx, err, "删除角色失败")
			//删除角色权限
			for _, v := range ids {
				err = s.DelRoleRule(ctx, v)
				utility.ErrIsNil(ctx, err)
			}
			//清除缓存
			service.GfCache().Remove(ctx, consts.CacheSysRole)
		})
		return err
	})
	return
}
