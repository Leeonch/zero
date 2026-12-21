package main

import (
	"context"
	"flag"

	"example.com/iam-service/internal/config"
	"example.com/iam-service/internal/rpc"
	"example.com/iam-service/internal/svc"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/logx"
)

func main() {
	file := flag.String("f", "etc/rpc.yaml", "configuration file")
	flag.Parse()

	var cfg config.RPCConfig
	conf.MustLoad(*file, &cfg)
	logx.MustSetup(cfg.Log)
	deps, err := svc.NewServiceContext(context.Background(), cfg.MySQL)
	logx.Must(err)
	defer deps.Close()

	logx.Must(rpc.Serve(cfg.GRPCListenOn))
}
