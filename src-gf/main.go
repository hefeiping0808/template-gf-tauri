package main

import (
	_ "src-gf/internal/packed"

	"github.com/gogf/gf/v2/os/gctx"

	"src-gf/internal/cmd"
)

func main() {
	cmd.Main.Run(gctx.GetInitCtx())
}
