package dept

import (
	"context"
	"easyuse/api/dept/v1"

	"easyuse/internal/consts"
	"easyuse/internal/dao"
	"easyuse/internal/model"
	"easyuse/internal/model/do"
	"easyuse/internal/model/entity"
	"easyuse/internal/service"
	"easyuse/utility"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
)

func init() {
	service.RegisterDeptService(New())
}

type sDeptService struct{}

func New() *sDeptService {
	return &sDeptService{}
}

// AddDept 添加部门
func (s *sDeptService) AddDept(ctx context.Context, req *v1.AddDeptReq) (err error) {
	err = g.Try(ctx, func(ctx context.Context) {
		_, err = dao.TSysDept.Ctx(ctx).Insert(do.TSysDept{
			ParentId:   req.ParentID,
			DeptName:   req.DeptName,
			SortOrder:  req.SortOrder,
			LeaderId:   req.LeaderID,
			LeaderName: req.LeaderName,
			Phone:      req.Phone,
			Email:      req.Email,
			Status:     req.Status,
			CreatedBy:  service.Context().GetUserId(ctx),
		})
		utility.ErrIsNil(ctx, err, "添加部门失败")
		// 删除缓存
		service.GfCache().Remove(ctx, consts.CacheSysDept)
	})
	return
}

// Edit 部门修改
func (s *sDeptService) UpdateDept(ctx context.Context, req *v1.UpdateDeptReq) (err error) {
	err = g.Try(ctx, func(ctx context.Context) {
		_, err = dao.TSysDept.Ctx(ctx).WherePri(req.DeptId).Update(do.TSysDept{
			ParentId: req.ParentID,
			DeptName: req.DeptName,
			//LeaderId :   req.LeaderId,         // 负责人ID（关联sys_user表）
			//LeaderName    req.Leader,
			Phone:     req.Phone,
			Email:     req.Email,
			Status:    req.Status,
			UpdatedBy: service.Context().GetUserId(ctx),
		})
		utility.ErrIsNil(ctx, err, "修改部门失败")
		// 删除缓存
		service.GfCache().Remove(ctx, consts.CacheSysDept)
	})
	return
}

func (s *sDeptService) DeleteDept(ctx context.Context, id int64) (err error) {
	err = g.Try(ctx, func(ctx context.Context) {
		var list []*entity.TSysDept
		err = dao.TSysDept.Ctx(ctx).Scan(&list)
		utility.ErrIsNil(ctx, err, "不存在部门信息")
		children := s.FindSonByParentId(list, id)
		ids := make([]int64, 0, len(list))
		for _, v := range children {
			ids = append(ids, v.Id)
		}
		ids = append(ids, id)
		_, err = dao.TSysDept.Ctx(ctx).Where(dao.TSysDept.Columns().Id+" in (?)", ids).Delete()
		utility.ErrIsNil(ctx, err, "删除部门失败")
		// 删除缓存
		service.GfCache().Remove(ctx, consts.CacheSysDept)
	})
	return
}

func (s *sDeptService) FindSonByParentId(deptList []*entity.TSysDept, deptId int64) []*entity.TSysDept {
	children := make([]*entity.TSysDept, 0, len(deptList))
	for _, v := range deptList {
		if v.ParentId == deptId {
			children = append(children, v)
			fChildren := s.FindSonByParentId(deptList, v.Id)
			children = append(children, fChildren...)
		}
	}
	return children
}

// GetListTree 部门树形菜单
func (s *sDeptService) GetListTree(pid int64, list []*entity.TSysDept) (deptTree []*model.SysDeptTreeRes) {
	deptTree = make([]*model.SysDeptTreeRes, 0, len(list))
	for _, v := range list {
		if v.ParentId == pid {
			t := &model.SysDeptTreeRes{
				TSysDept: v,
			}
			child := s.GetListTree(v.Id, list)
			if len(child) > 0 {
				t.Children = child
			}
			deptTree = append(deptTree, t)
		}
	}
	return
}

// GetByDeptId 通过部门id获取部门信息
func (s *sDeptService) GetByDeptId(ctx context.Context, deptId int64) (dept *entity.TSysDept, err error) {
	var depts []*entity.TSysDept
	depts, err = s.GetFromCache(ctx)
	if err != nil {
		return
	}
	for _, v := range depts {
		if v.Id == deptId {
			dept = v
			break
		}
	}
	return
}

func (s *sDeptService) GetFromCache(ctx context.Context) (list []*entity.TSysDept, err error) {
	err = g.Try(ctx, func(ctx context.Context) {
		cache := service.GfCache()
		//从缓存获取
		iList := cache.GetOrSetFuncLock(ctx, consts.CacheSysDept, func(ctx context.Context) (value interface{}, err error) {
			err = dao.TSysDept.Ctx(ctx).Scan(&list)
			utility.ErrIsNil(ctx, err, "获取部门列表失败")
			value = list
			return
		}, 0, consts.CacheSysAuthTag)
		if !iList.IsEmpty() {
			err = gconv.Struct(iList, &list)
			utility.ErrIsNil(ctx, err)
		}
	})
	return
}

func (s *sDeptService) GetList(ctx context.Context, req *v1.SearchDeptReq) (list []*entity.TSysDept, err error) {
	list, err = s.GetFromCache(ctx)
	if err != nil {
		return
	}
	rList := make([]*entity.TSysDept, 0, len(list))
	if req.DeptName != "" || req.Status != "" {
		for _, v := range list {
			if req.DeptName != "" && !gstr.ContainsI(v.DeptName, req.DeptName) {
				continue
			}
			if req.Status != "" && v.Status != gconv.Int(req.Status) {
				continue
			}
			rList = append(rList, v)
		}
		list = rList
	}
	return
}
