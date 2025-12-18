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

// addRoute 注册路由，同时把路由级中间件与全局中间件串联
func (engine *Engine) addRoute(method string, pattern string, handlers ...HandlerFunc) {
	wrapper := func(c *Context) {
		c.handlers = append(engine.middlewares, handlers...)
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
	n, params := engine.router.getRoute(c.Method, c.Path)
	if n != nil {
		c.Params = params
		key := c.Method + "-" + n.pattern
		handler := engine.router.handlers[key]
		handler(c)
		return
	}
	c.String(http.StatusNotFound, "404 NOT FOUND: %s\n", c.Path)
}

type RouterGroup struct {
	prefix string
	engine *Engine
}

func (engine *Engine) Group(prefix string) *RouterGroup {
	return &RouterGroup{prefix: prefix, engine: engine}
}

func (g *RouterGroup) Group(prefix string) *RouterGroup {
	return &RouterGroup{prefix: joinPath(g.prefix, prefix), engine: g.engine}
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
	g.engine.addRoute(method, joinPath(g.prefix, pattern), handlers...)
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
