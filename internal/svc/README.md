# 依赖组装

每个进程单独创建 ServiceContext。配置 MySQL 时建立连接池并检查连接，退出时调用 Close 释放资源。
