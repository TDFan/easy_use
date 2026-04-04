package log

import (
	"context"
	"easyuse/api/log/v1"

	"easyuse/internal/consts"
	"easyuse/internal/dao"
	"easyuse/internal/model"
	"easyuse/internal/model/do"
	"easyuse/internal/service"
	"easyuse/utility"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/grpool"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/mssola/user_agent"
)

func init() {
	service.RegisterLoginLogService(NewLoginLogService())
}

type sLoginLogService struct {
	Pool *grpool.Pool
}

func NewLoginLogService() *sLoginLogService {
	return &sLoginLogService{
		Pool: grpool.New(100),
	}
}

func (s *sLoginLogService) Invoke(ctx context.Context, data *model.LoginLogParams) {
	s.Pool.Add(
		ctx,
		func(ctx context.Context) {
			//写入日志数据
			s.LoginLog(ctx, data)
		},
	)
}

func (s *sLoginLogService) List(ctx context.Context, req *v1.LoginLogSearchReq) (res *v1.LoginLogSearchRes, err error) {
	res = new(v1.LoginLogSearchRes)
	if req.PageNum == 0 {
		req.PageNum = 1
	}
	res.CurrentPage = req.PageNum
	if req.PageSize == 0 {
		req.PageSize = consts.PageSize
	}
	m := dao.TSysLoginLog.Ctx(ctx)
	order := "info_id DESC"
	if req.LoginName != "" {
		m = m.Where("login_name like ?", "%"+req.LoginName+"%")
	}
	if req.Status != "" {
		m = m.Where("status", gconv.Int(req.Status))
	}
	if req.Ipaddr != "" {
		m = m.Where("ipaddr like ?", "%"+req.Ipaddr+"%")
	}
	if req.LoginLocation != "" {
		m = m.Where("login_location like ?", "%"+req.LoginLocation+"%")
	}
	if len(req.DateRange) != 0 {
		m = m.Where("login_time >=? AND login_time <=?", req.DateRange[0], req.DateRange[1])
	}
	if req.SortName != "" {
		if req.SortOrder != "" {
			order = req.SortName + " " + req.SortOrder
		} else {
			order = req.SortName + " DESC"
		}
	}
	err = g.Try(ctx, func(ctx context.Context) {
		res.Total, err = m.Count()
		utility.ErrIsNil(ctx, err, "获取日志失败")
		err = m.Page(req.PageNum, req.PageSize).Order(order).Scan(&res.List)
		utility.ErrIsNil(ctx, err, "获取日志数据失败")
	})
	return
}

func (s *sLoginLogService) DeleteLoginLogByIds(ctx context.Context, ids []int) (err error) {
	err = g.Try(ctx, func(ctx context.Context) {
		_, err = dao.TSysLoginLog.Ctx(ctx).Delete("info_id in (?)", ids)
		utility.ErrIsNil(ctx, err, "删除失败")
	})
	return
}

func (s *sLoginLogService) ClearLoginLog(ctx context.Context) (err error) {
	err = g.Try(ctx, func(ctx context.Context) {
		_, err = g.DB().Ctx(ctx).Exec(ctx, "truncate "+dao.TSysLoginLog.Table())
		utility.ErrIsNil(ctx, err, "清除失败")
	})
	return
}

func (s *sLoginLogService) LoginLog(ctx context.Context, params *model.LoginLogParams) {
	ua := user_agent.New(params.UserAgent)
	browser, _ := ua.Browser()
	loginData := &do.TSysLoginLog{
		LoginName:     params.Username,
		Ipaddr:        params.Ip,
		LoginLocation: utility.GetCityByIp(params.Ip),
		Browser:       browser,
		Os:            ua.OS(),
		Status:        params.Status,
		Msg:           params.Msg,
		LoginTime:     gtime.Now(),
		Module:        params.Module,
	}
	_, err := dao.TSysLoginLog.Ctx(ctx).Insert(loginData)
	if err != nil {
		g.Log().Error(ctx, err)
	}
}
