package main

import (
	"context"
	"flag"
	"net/http"

	"example.com/iam-service/internal/config"
	"example.com/iam-service/internal/server/handler"
	"example.com/iam-service/internal/svc"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest"
)

func main() {
	cfg := mustLoadConfig()

	deps := mustNewServiceContext(cfg.MySQL)
	defer deps.Close()

	server := rest.MustNewServer(cfg.RestConf)
	defer server.Stop()

	registerRoutes(server)
	server.Start()
}

func mustLoadConfig() config.HTTPConfig {
	file := flag.String("f", "etc/server.yaml", "configuration file")
	flag.Parse()

	var cfg config.HTTPConfig
	conf.MustLoad(*file, &cfg)
	return cfg
}

func mustNewServiceContext(mysqlConfig *config.MySQLConfig) *svc.ServiceContext {
	deps, err := svc.NewServiceContext(context.Background(), mysqlConfig)
	logx.Must(err)
	return deps
}

func registerRoutes(server *rest.Server) {
	server.AddRoute(rest.Route{
		Method:  http.MethodGet,
		Path:    "/healthz",
		Handler: handler.Health,
	})
}
