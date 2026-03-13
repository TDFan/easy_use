package main

import (
	_ "easyuse/internal/packed"

	"github.com/gogf/gf/v2/os/gctx"

	"easyuse/internal/cmd"
)

func main() {
	cmd.Main.Run(gctx.GetInitCtx())
}
