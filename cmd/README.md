# 程序入口

server 对应 src/iam-server，service 对应 src/iam-service，rpc 对应 src/iam-rpc。每个 main.go 读取自己的配置并创建独立的 ServiceContext。启动命令见[项目说明](../README.md)。
