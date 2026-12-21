package main

import (
	"context"
	"flag"

	"example.com/iam-service/internal/config"
	"example.com/iam-service/internal/svc"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest"
)

func main() {
	file := flag.String("f", "etc/service.yaml", "configuration file")
	flag.Parse()

	var cfg config.HTTPConfig
	conf.MustLoad(*file, &cfg)
	deps, err := svc.NewServiceContext(context.Background(), cfg.MySQL)
	logx.Must(err)
	defer deps.Close()

	server := rest.MustNewServer(cfg.RestConf)
	defer server.Stop()
	server.Start()
}
