package hello

import (
	"context"
	"easyuse/api/hello"
	v1 "easyuse/api/hello/v1"

	"github.com/gogf/gf/v2/frame/g"
)

type Controller struct{}

func NewV1() hello.IHelloV1 {
	return &Controller{}
}

func (c *Controller) Hello(ctx context.Context, req *v1.HelloReq) (res *v1.HelloRes, err error) {
	g.RequestFromCtx(ctx).Response.Writeln("Hello World!")
	return
}
