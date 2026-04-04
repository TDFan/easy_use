package log

import (
	"context"
	"easyuse/api/log/v1"
	"easyuse/internal/consts"
	"easyuse/internal/dao"
	"easyuse/internal/model"
	"easyuse/internal/model/do"
	"easyuse/internal/model/entity"
	"easyuse/internal/service"
	"easyuse/utility"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/grpool"
	"github.com/gogf/gf/v2/os/gtime"
)

type sOperateLogService struct {
	Pool *grpool.Pool
}

func init() {
	service.RegisterOperateLogService(NewOperateLog())
}

func NewOperateLog() *sOperateLogService {
	return &sOperateLogService{
		Pool: grpool.New(100),
	}
}

// OperationLog 操作日志写入
func (s *sOperateLogService) OperationLog(r *ghttp.Request) {
	userInfo := service.Context().GetLoginUser(r.GetCtx())
	if userInfo == nil {
		return
	}
	url := r.Request.URL //请求地址
	//获取菜单
	//获取地址对应的菜单id
	//menuList, err := service.SysAuthRule().GetMenuList(r.GetCtx())
	//if err != nil {
	//	g.Log().Error(r.GetCtx(), err)
	//	return
	//}
	var menu *model.SysAuthRuleInfoRes
	//path := gstr.TrimLeft(url.Path, "/")
	//for _, m := range menuList {
	//	if gstr.Equal(m.Name, path) {
	//		menu = m
	//		break
	//	}
	//}
	data := &model.SysOperLogAdd{
		User:         userInfo,
		Menu:         menu,
		Url:          url,
		Params:       r.GetMap(),
		Method:       r.Method,
		ClientIp:     utility.GetClientIp(r.GetCtx()),
		OperatorType: 1,
	}
	s.Invoke(gctx.New(), data)
}

func (s *sOperateLogService) Invoke(ctx context.Context, data *model.SysOperLogAdd) {
	s.Pool.Add(ctx, func(ctx context.Context) {
		//写入日志数据
		s.operationLogAdd(ctx, data)
	})
}

// OperationLogAdd 添加操作日志
func (s *sOperateLogService) operationLogAdd(ctx context.Context, data *model.SysOperLogAdd) {
	menuTitle := ""
	if data.Menu != nil {
		menuTitle = data.Menu.Title
	}
	dept, err := service.DeptService().GetByDeptId(ctx, data.User.DeptId)
	if err != nil {
		g.Log().Error(ctx, err)
		return
	}
	if dept == nil {
		dept = &entity.TSysDept{}
	}
	insertData := &do.TSysOperLog{
		Title:         menuTitle,
		Method:        data.Url.Path,
		RequestMethod: data.Method,
		OperatorType:  data.OperatorType,
		OperName:      data.User.UserName,
		//DeptName:      dept.DeptName,
		OperIp:       data.ClientIp,
		OperLocation: utility.GetCityByIp(data.ClientIp),
		OperTime:     gtime.Now(),
		OperParam:    data.Params,
	}
	rawQuery := data.Url.RawQuery
	if rawQuery != "" {
		rawQuery = "?" + rawQuery
	}
	insertData.OperUrl = data.Url.Path + rawQuery
	_, err = dao.TSysOperLog.Ctx(ctx).Insert(insertData)
	if err != nil {
		g.Log().Error(ctx, err)
	}
}

func (s *sOperateLogService) List(ctx context.Context, req *v1.SysOperLogSearchReq) (listRes *v1.SysOperLogSearchRes, err error) {
	listRes = new(v1.SysOperLogSearchRes)
	err = g.Try(ctx, func(ctx context.Context) {
		m := dao.TSysOperLog.Ctx(ctx)
		if req.Title != "" {
			m = m.Where(dao.TSysOperLog.Columns().Title+" = ?", req.Title)
		}
		if req.RequestMethod != "" {
			m = m.Where(dao.TSysOperLog.Columns().RequestMethod+" = ?", req.RequestMethod)
		}
		if req.OperName != "" {
			m = m.Where(dao.TSysOperLog.Columns().OperName+" like ?", "%"+req.OperName+"%")
		}
		//if len(req.DateRange) != 0 {
		//	m = m.Where("oper_time >=? AND oper_time <=?", req.DateRange[0], req.DateRange[1])
		//}
		//listRes.Total, err = m.Count()
		utility.ErrIsNil(ctx, err, "获取总行数失败")
		if req.PageNum == 0 {
			req.PageNum = 1
		}
		listRes.CurrentPage = req.PageNum
		if req.PageSize == 0 {
			req.PageSize = consts.PageSize
		}
		order := "oper_id DESC"
		if req.OrderBy != "" {
			order = req.OrderBy
		}
		var res []*model.SysOperLogInfoRes
		err = m.Fields(v1.SysOperLogSearchRes{}).Page(req.PageNum, req.PageSize).Order(order).Scan(&res)
		utility.ErrIsNil(ctx, err, "获取数据失败")
		listRes.List = make([]*model.SysOperLogListRes, len(res))
		for k, v := range res {
			listRes.List[k] = &model.SysOperLogListRes{
				OperId:        v.OperId,
				Title:         v.Title,
				RequestMethod: v.RequestMethod,
				OperName:      v.OperName,
				DeptName:      v.DeptName,
				OperUrl:       v.OperUrl,
				OperIp:        v.OperIp,
				OperLocation:  v.OperLocation,
				OperParam:     v.OperParam,
				OperTime:      v.OperTime,
			}
		}
	})
	return
}

func (s *sOperateLogService) GetByOperId(ctx context.Context, operId uint64) (res *model.SysOperLogInfoRes, err error) {
	err = g.Try(ctx, func(ctx context.Context) {
		err = dao.TSysOperLog.Ctx(ctx).WithAll().Where(dao.TSysOperLog.Columns().OperId, operId).Scan(&res)
		utility.ErrIsNil(ctx, err, "获取信息失败")
	})
	return
}

func (s *sOperateLogService) DeleteByIds(ctx context.Context, ids []uint64) (err error) {
	err = g.Try(ctx, func(ctx context.Context) {
		_, err = dao.TSysOperLog.Ctx(ctx).Delete("oper_id in (?)", ids)
		utility.ErrIsNil(ctx, err, "删除失败")
	})
	return
}

func (s *sOperateLogService) ClearLog(ctx context.Context) (err error) {
	err = g.Try(ctx, func(ctx context.Context) {
		_, err = g.DB().Ctx(ctx).Exec(ctx, "truncate "+dao.TSysOperLog.Table())
		utility.ErrIsNil(ctx, err, "清除失败")
	})
	return
}
