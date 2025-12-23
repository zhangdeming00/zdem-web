package zdem

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"time"
)

// HandlerFunc 定义每个处理函数的签名
// 通过 Context 在一次请求周期中共享数据与执行流
type HandlerFunc func(ctx *Context)

// Engine 是框架的核心对象，负责：
// - 维护路由树
// - 维护全局中间件
// - 实现 http.Handler 接口，接管请求生命周期
type Engine struct {
	router      *router
	middlewares []HandlerFunc
}

// New 创建一个 Engine 实例
func New() *Engine {
	return &Engine{
		router: newRouter(),
	}
}

// Default 创建一个带有默认中间件 (Logger, Recovery) 的 Engine 实例
func Default() *Engine {
	engine := New()
	engine.Use(Logger(), Recovery())
	return engine
}

// addRoute 注册路由
func (engine *Engine) addRoute(method string, pattern string, handlers ...HandlerFunc) {
	wrapper := func(c *Context) {
		// 之前是：c.handlers = append(engine.middlewares, handlers...)
		// 这会导致 c.handlers 被重置，忽略了 ServeHTTP 中设置的最新中间件

		// 现在改为：直接将 handlers 追加到 c.handlers 后面
		// 这样 c.handlers 就会是 [ServeHTTP设置的全局中间件] + [路由级handlers]
		c.handlers = append(c.handlers, handlers...)
		c.Next()
	}
	engine.router.addRoute(method, pattern, wrapper)
}

func (engine *Engine) GET(pattern string, handlers ...HandlerFunc) {
	engine.addRoute("GET", pattern, handlers...)
}

func (engine *Engine) POST(pattern string, handlers ...HandlerFunc) {
	engine.addRoute("POST", pattern, handlers...)
}

func (engine *Engine) PUT(pattern string, handlers ...HandlerFunc) {
	engine.addRoute("PUT", pattern, handlers...)
}

func (engine *Engine) DELETE(pattern string, handlers ...HandlerFunc) {
	engine.addRoute("DELETE", pattern, handlers...)
}

func (engine *Engine) Use(mw ...HandlerFunc) {
	engine.middlewares = append(engine.middlewares, mw...)
}

func (engine *Engine) Run(addr string) (err error) {
	// 自动注册文档路由
	engine.GET("/doc", func(c *Context) {
		c.HTML(200, engine.router.Doc())
	})

	server := &http.Server{
		Addr:    addr,
		Handler: engine,
	}

	// 启动一个 goroutine 监听服务
	go func() {
		fmt.Printf("zdem server listening on %s\n", addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Printf("listen: %s\n", err)
		}
	}()

	// 等待中断信号 (Ctrl+C)
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit
	fmt.Println("\nShutdown Server ...")

	// 设置 5 秒的超时时间
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		return fmt.Errorf("server shutdown error: %v", err)
	}
	fmt.Println("Server exiting")
	return nil
}

func (engine *Engine) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	c := NewContext(w, req)

	// 即使没有匹配到路由，也要执行全局中间件（例如 Logger 和 CORS）
	// 因为 CORS 处理 OPTIONS 请求是在中间件里做的，如果这里直接 404，CORS 就会失效

	// 构造一个临时的 handlers 链，用于存放全局中间件
	// 注意：这里我们重新构建中间件链，而不是使用注册路由时的快照
	// 这样可以确保最新的中间件（如 CORS）生效
	c.handlers = make([]HandlerFunc, 0, len(engine.middlewares)+1)
	c.handlers = append(c.handlers, engine.middlewares...)

	n, params := engine.router.getRoute(c.Method, c.Path)
	if n != nil {
		c.Params = params
		key := c.Method + "-" + n.pattern

		handler := engine.router.handlers[key]
		handler(c)
	} else {
		// 404 情况
		c.handlers = append(c.handlers, func(c *Context) {
			c.String(http.StatusNotFound, "404 NOT FOUND: %s\n", c.Path)
		})
		c.Next()
	}
}

type RouterGroup struct {
	prefix      string
	engine      *Engine
	middlewares []HandlerFunc // 支持分组中间件
}

func (engine *Engine) Group(prefix string) *RouterGroup {
	return &RouterGroup{
		prefix: prefix,
		engine: engine,
	}
}

func (g *RouterGroup) Group(prefix string) *RouterGroup {
	return &RouterGroup{
		prefix:      joinPath(g.prefix, prefix),
		engine:      g.engine,
		middlewares: g.middlewares, // 继承父分组的中间件
	}
}

// Use 添加分组中间件
func (g *RouterGroup) Use(middlewares ...HandlerFunc) {
	g.middlewares = append(g.middlewares, middlewares...)
}

func joinPath(a, b string) string {
	if a == "" {
		a = "/"
	}
	if b == "" {
		return a
	}
	if a == "/" {
		a = ""
	}
	if a[len(a)-1] == '/' && b[0] == '/' {
		return a + b[1:]
	}
	if a[len(a)-1] != '/' && b[0] != '/' {
		return a + "/" + b
	}
	return a + b
}

func (g *RouterGroup) addRoute(method string, pattern string, handlers ...HandlerFunc) {
	// 将分组中间件 + 路由Handler 组合起来
	finalHandlers := append(g.middlewares, handlers...)
	g.engine.addRoute(method, joinPath(g.prefix, pattern), finalHandlers...)
}

func (g *RouterGroup) GET(pattern string, handlers ...HandlerFunc) {
	g.addRoute("GET", pattern, handlers...)
}
func (g *RouterGroup) POST(pattern string, handlers ...HandlerFunc) {
	g.addRoute("POST", pattern, handlers...)
}
func (g *RouterGroup) PUT(pattern string, handlers ...HandlerFunc) {
	g.addRoute("PUT", pattern, handlers...)
}
func (g *RouterGroup) DELETE(pattern string, handlers ...HandlerFunc) {
	g.addRoute("DELETE", pattern, handlers...)
}
