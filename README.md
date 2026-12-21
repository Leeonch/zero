# IAM Service

从 NestJS 迁移到 Go 的 IAM 项目。三个程序共用一个 Go 模块，可分别编译、启动和部署。在仓库根目录打开三个终端，按需运行以下命令。

| 程序 | 启动命令 | 默认监听 | 当前可验证的接口 |
| --- | --- | --- | --- |
| 客户端 HTTP | `go run ./cmd/service` | `0.0.0.0:3000` | 暂无路由 |
| 管理端 HTTP | `go run ./cmd/server` | `127.0.0.1:3001` | [GET /healthz](http://127.0.0.1:3001/healthz) |
| 内部 gRPC | `go run ./cmd/rpc` | `127.0.0.1:50051` | `grpc.health.v1.Health/Check`，服务名为空 |

原来的 `cmd/iam` 已拆分。旧配置中的 HTTP 字段放进客户端配置，GRPCListenOn 放进 RPC 配置。需要 MySQL 的进程分别配置连接。健康检查仅表示进程可响应，IAM 业务接口待迁移。

[程序入口](cmd/README.md) · [配置和 MySQL](etc/README.md) · [内部包](internal/README.md)

默认使用开发配置，输出纯文本并关闭统计日志。生产环境用 `-f etc/<入口名>.prod.yaml` 启用 JSON 日志，详见[日志配置](etc/README.md#日志)。

运行 `go test ./...` 检查全部包。
