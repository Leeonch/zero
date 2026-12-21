# 内部包

- [server](server/README.md) 供管理后台调用。
- [service](service/README.md) 供 Web、App 和小程序调用。
- [rpc](rpc/README.md) 供业务后端调用。
- config 定义配置，svc 组装进程内依赖，httpapi 放共享 HTTP 辅助代码。
- authentication、rbac、session 和 user 负责可跨入口复用的 IAM 业务。各进程独立持有内存和数据库连接池。
