package main

import (
	"gbsgf/internal/global"
	_ "gbsgf/internal/packed"

	_ "gbsgf/internal/logic"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"

	"github.com/gogf/gf/v2/os/gctx"

	"gbsgf/internal/cmd"
)

func main() {
	var ctx = gctx.GetInitCtx()
	global.Init(ctx)
	cmd.Main.Run(ctx)
}
