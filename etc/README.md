# etc

放服务运行时读取的配置文件。server.yaml 和 service.yaml 分别配置管理端和客户端 HTTP，rpc.yaml 配置 gRPC 监听地址。部署时可以用 `-f` 指定其他配置文件。

## 日志

三个入口默认读取各自的开发配置（`etc/<入口名>.yaml`），以纯文本输出到控制台。设置 `Log.Stat: false` 关闭统计日志，保留请求和错误日志。

生产环境用 `-f` 指定完整的生产配置。日志以 JSON 输出到控制台，保留统计日志。按需分别启动各进程。

```powershell
go run ./cmd/server -f etc/server.prod.yaml
go run ./cmd/service -f etc/service.prod.yaml
go run ./cmd/rpc -f etc/rpc.prod.yaml
```

修改配置后需重启对应进程。自定义配置文件时，请一并复制对应环境的 `Log` 配置。

## MySQL

需要连接 MySQL 时，将对应入口的 YAML 文件复制为本地配置，并加入以下配置。默认端口为 `3306`，默认启用 TLS 并验证服务器证书。

```yaml
MySQL:
  Host: db.example.com
  Port: 3306
  User: iam_reader
  Database: iam_test
```

测试环境使用未受本机信任的证书时，可以在本地配置中设置 `TLSSkipVerify: true`。连接仍使用 TLS，此设置会跳过服务器证书校验。

在 PowerShell 中将密码读入当前会话的环境变量，再用本地配置启动。

```powershell
$env:IAM_MYSQL_PASSWORD = Read-Host -MaskInput 'MySQL 密码'
go run ./cmd/service -f <本地配置路径>
```

对应原 NestJS 的 `env/` 及 `src/app.module.ts` 中的 `ConfigModule` 加载方式。Go 侧的配置字段定义在 [`internal/config/`](../internal/config/README.md)。
