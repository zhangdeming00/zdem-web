// Package zdem 提供一个极简的 Go Web 框架实现
// 特性：
// - 基于 Trie 的路由匹配，支持 :param 与 *splat
// - 中间件机制（如日志、参数校验等），通过 Context.Next 串联
// - 简单的 Handler 注册：GET/POST/PUT/DELETE
// - 结合 Context 封装常用响应方法
package zdem

import (
    "fmt"
    "net/http"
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

// addRoute 注册路由，同时把路由级中间件与全局中间件串联
func (engine *Engine) addRoute(method string, pattern string, handlers ...HandlerFunc) {
    wrapper := func(c *Context) {
        // 运行顺序：全局中间件 -> 路由级中间件/最终处理器
        c.handlers = append(engine.middlewares, handlers...)
        c.Next()
    }
    engine.router.addRoute(method, pattern, wrapper)
}

// GET 注册 GET 路由
func (engine *Engine) GET(pattern string, handlers ...HandlerFunc) {
    engine.addRoute("GET", pattern, handlers...)
}

// POST 注册 POST 路由
func (engine *Engine) POST(pattern string, handlers ...HandlerFunc) {
    engine.addRoute("POST", pattern, handlers...)
}

// PUT 注册 PUT 路由
func (engine *Engine) PUT(pattern string, handlers ...HandlerFunc) {
    engine.addRoute("PUT", pattern, handlers...)
}

// DELETE 注册 DELETE 路由
func (engine *Engine) DELETE(pattern string, handlers ...HandlerFunc) {
    engine.addRoute("DELETE", pattern, handlers...)
}

// Use 注册全局中间件（按注册顺序执行）
func (engine *Engine) Use(mw ...HandlerFunc) {
    engine.middlewares = append(engine.middlewares, mw...)
}

// Run 启动 HTTP 服务器
func (engine *Engine) Run(addr string) (err error) {
    fmt.Printf("zdem server listening on %s\n", addr)
    return http.ListenAndServe(addr, engine)
}

// ServeHTTP 实现 http.Handler，负责：
// - 根据请求方法与路径匹配路由
// - 写入路径参数到 Context
// - 触发处理链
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

// 路由分组，实现类似 Spring Boot 的模块化组织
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
    if a == "" { a = "/" }
    if b == "" { return a }
    if a == "/" { a = "" }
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

func (g *RouterGroup) GET(pattern string, handlers ...HandlerFunc)    { g.addRoute("GET", pattern, handlers...) }
func (g *RouterGroup) POST(pattern string, handlers ...HandlerFunc)   { g.addRoute("POST", pattern, handlers...) }
func (g *RouterGroup) PUT(pattern string, handlers ...HandlerFunc)    { g.addRoute("PUT", pattern, handlers...) }
func (g *RouterGroup) DELETE(pattern string, handlers ...HandlerFunc) { g.addRoute("DELETE", pattern, handlers...) }
