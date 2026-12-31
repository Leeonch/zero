# 管理端 HTTP 启动流程

对照 [main.go](./main.go) 阅读。先看 `main()` 中的启动顺序，再往下看配置加载、依赖初始化和路由注册的具体实现。

```go
// 声明当前文件属于 main 包。Go 可执行程序的入口函数 main 就定义在这个包里。
package main

// 用括号一次导入多个包。这里用空行分隔标准库、项目内部包和第三方包，gofmt 在各组内排序。
import (
	"context"  // 为启动阶段的数据库连接检查提供上下文。
	"flag"     // 定义和解析命令行参数。
	"net/http" // 提供 http.MethodGet 等 HTTP 方法常量。

	"example.com/iam-service/internal/config"         // 定义 HTTPConfig 和 MySQLConfig 等配置类型。
	"example.com/iam-service/internal/server/handler" // 提供管理端的 HTTP 请求处理函数。
	"example.com/iam-service/internal/svc"            // 创建和管理数据库连接池等共享依赖。

	"github.com/zeromicro/go-zero/core/conf" // 读取配置文件并填充结构体。
	"github.com/zeromicro/go-zero/core/logx" // 记录日志，这里用它处理启动错误。
	"github.com/zeromicro/go-zero/rest"      // 创建 HTTP 服务并注册路由。
)

// 程序从 main 函数开始执行启动流程。它没有参数，也没有返回值。
func main() {
	// 读取配置。:= 声明局部变量 cfg，Go 根据函数的返回值推断其类型为 config.HTTPConfig。
	cfg := mustLoadConfig()

	// 取出可选的 MySQL 配置，初始化共享依赖。deps 是指向 svc.ServiceContext 的指针。
	deps := mustNewServiceContext(cfg.MySQL)
	// defer 将 Close 推迟到 main 返回前执行。如果创建了数据库连接池，届时会关闭它。
	defer deps.Close()

	// RestConf 是 HTTPConfig 的嵌入字段。go-zero 用它创建 HTTP 服务器，此时还没有开始监听。
	server := rest.MustNewServer(cfg.RestConf)
	// 多个 defer 按注册的逆序执行。main 正常返回时，先调用 Stop 关闭日志，再调用 deps.Close。
	defer server.Stop()

	// 把服务器指针传给 registerRoutes，在刚创建的服务器上注册路由。
	registerRoutes(server)
	// 开始监听配置中的地址和端口，接收 HTTP 请求。服务运行期间，main 会阻塞在这里。
	server.Start()
}

// 空括号表示无需传参，括号后的 config.HTTPConfig 是返回值类型。
// 函数名中的 must 是命名惯例，表示加载失败时会中止启动。
func mustLoadConfig() config.HTTPConfig {
	// 注册字符串参数 -f。三个实参依次是参数名、默认路径和帮助文本。
	// flag.String 返回 *string，也就是指向字符串的指针。
	file := flag.String("f", "etc/server.yaml", "configuration file")
	// 解析命令行参数。未指定 -f 时使用默认路径，传入 -f etc/server.prod.yaml 时使用生产配置。
	flag.Parse()

	// 用 var 声明一个 HTTPConfig 变量。此时各字段都是对应类型的零值。
	var cfg config.HTTPConfig
	// *file 取出路径字符串，&cfg 取出 cfg 的地址，让 MustLoad 把配置写入 cfg。加载失败时程序退出。
	conf.MustLoad(*file, &cfg)
	// 将填好配置的结构体作为返回值，交给 main 中的 cfg。
	return cfg
}

// 参数和返回值类型前的 * 都表示指针。没有配置 MySQL 时，mysqlConfig 为 nil。
func mustNewServiceContext(mysqlConfig *config.MySQLConfig) *svc.ServiceContext {
	// context.Background() 提供启动阶段的根上下文。用 deps 和 err 分别接收依赖对象和错误。
	// 如果配置了 MySQL，NewServiceContext 会创建连接池并检查连接。
	deps, err := svc.NewServiceContext(context.Background(), mysqlConfig)
	// err 为 nil 时继续执行，否则记录错误并中止启动。
	logx.Must(err)
	// 把依赖对象的指针返回给 main，由 main 安排何时关闭资源。
	return deps
}

// 接收指向服务器的指针。这个函数直接在服务器上注册路由，无需返回值。
func registerRoutes(server *rest.Server) {
	// 用 rest.Route{...} 创建路由结构体，作为参数传给 AddRoute。
	server.AddRoute(rest.Route{
		// Method 指定 HTTP 方法。标准库常量 http.MethodGet 的值是 "GET"。
		Method:  http.MethodGet,
		// Path 指定请求路径。结合上一行，这条路由匹配 GET /healthz。
		Path:    "/healthz",
		// 这里传入函数本身，所以不加调用括号。请求匹配时，go-zero 调用 handler.Health，返回 HTTP 200。
		Handler: handler.Health,
	})
}
```
