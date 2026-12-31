# IAM 服务

本项目以学习 Go 为目的，同时将现有的 NestJS `iam-server` 迁移到 Go。优先采用简明、符合 Go 惯例的写法，方便阅读和学习。按功能逐步迁移，并对照原服务验证行为。

Go 模块 `example.com/iam-service` 包含三个独立程序。客户端暂未注册路由，管理端提供 GET /healthz，gRPC 仅提供健康检查。

## 用 TypeScript 学习 Go

当用户觉得某段 Go 代码难以理解时，先展示相关的 Go 代码，再用一个简短的 TypeScript 示例模拟它的行为。用相同的输入逐步对照两段代码的执行过程，最后指出哪些地方无法直接类比，并解释 Go 在这些地方的实际行为。

## 仓库布局

- `cmd/server/`、`cmd/service/`、`cmd/rpc/` 分别启动管理端 HTTP、客户端 HTTP 和 gRPC。
- `etc/` 保存运行配置，`internal/config/` 定义对应的 Go 配置类型。
- `internal/svc/` 组装服务的共享依赖。
- `internal/server/` 和 `internal/service/` 分别管理各自的 HTTP 请求处理、用例和类型。
- `internal/httpapi/` 可用于存放共用的 HTTP 协议辅助代码，`internal/rpc/` 存放 gRPC 服务实现。
- `internal/authentication/`、`internal/rbac/`、`internal/session/` 和 `internal/user/` 用于存放 IAM 业务代码。

## 实现与迁移

- 在 HTTP 或 gRPC 层处理各自协议的请求解析和响应。将可以复用的 IAM 规则放在 `internal/` 下负责该业务的包中，供两种协议的入口调用。
- 通过构造函数显式传入共享依赖。在调用业务逻辑和访问数据时传递请求的上下文。
- 迁移功能时，先阅读相关目录的 README，再查看原 NestJS 仓库 `C:\Users\vc007\Desktop\github\iam-server`（相对于本仓库为 `../iam-server`）的源码，核对已有行为和公开契约。实现时遵循本仓库的 Go 包布局。
- 除非任务要求修改契约，否则保留现有调用方可观察到的行为。迁移 IAM 功能时，根据原实现核对相关的身份认证、授权和会话行为。

## 开发与验证

在仓库根目录运行以下命令。

```sh
go run ./cmd/service
go run ./cmd/server
go run ./cmd/rpc
go test ./...
```

使用 `gofmt` 格式化改动过的 Go 文件。修改启动流程、配置或路由时，启动服务并验证受影响的入口。默认监听地址定义在 `etc/` 中，可以通过 `-f` 指定其他配置文件。
