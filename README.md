# ZDEM Web Framework

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.20+-00ADD8?style=flat-square&logo=go" alt="Go Version" />
  <img src="https://img.shields.io/badge/License-MIT-green?style=flat-square" alt="License" />
  <img src="https://img.shields.io/badge/ORM-Built--in-orange?style=flat-square" alt="ORM" />
</p>

> **麻雀虽小，五脏俱全。**  
> 一个专为 Go 初学者和快速开发设计的轻量级全栈 Web 框架。

**ZDEM** (Zhang Deming's Easy Model) 是一个现代化的 Go Web 框架，它不仅提供了高性能的 **Trie 路由**和灵活的**中间件**机制，还内置了轻量级的 **ORM** 和 **事务管理**。无需拼凑各种第三方库，引入一个包即可完成 Web 服务开发。

---

## ✨ 核心亮点

- 🚀 **极速路由**: 基于 Radix Tree (Trie) 实现的动态路由，支持参数匹配 (`:id`) 和通配符 (`*path`)。
- 🛠 **全栈工具**: 内置 Context 上下文、JSON 参数自动绑定、表单解析、日志记录。
- 🛡️ **安全增强**: 内置智能 CORS 中间件，支持动态 Header 和 Origin 检查，轻松搞定跨域问题。
- 💾 **内置 ORM**: 告别繁琐的 SQL 拼接，支持链式调用 (`Where`, `Find`, `Create`)，支持 Struct 映射。
- 🔄 **事务支持**: 完美支持数据库事务 (`Begin`, `Commit`, `Rollback`)，保障数据一致性。
- 🔍 **调试友好**: 提供详细的 Debug 模式，路由、参数、SQL 执行一目了然。
- 📝 **零门槛**: 代码结构清晰，核心源码注释详细，是学习 Go Web 框架实现的最佳范本。

## 📦 快速开始

### 1. 安装
```bash
go get gitee.com/zhang-deming-666/zdem-web
```

### 2. 5行代码启动服务
```go
package main
import "gitee.com/zhang-deming-666/zdem-web"

func main() {
    r := zdem.New()
    r.GET("/", func(c *zdem.Context) {
        c.String(200, "Hello, ZDEM!")
    })
    r.Run(":8080")
}
```

## 📚 功能导航
- [安装与配置](#安装)
- [路由与中间件](#核心-api)
- [请求上下文 (Context)](#请求上下文-context)
- [ORM 数据库操作](#数据库与-orm-重点)
- [开发者指南](#开发者指南)

---

## 核心 API

### 路由注册
```go
r.GET("/path", handler)
r.POST("/path", middleware, handler)
r.PUT("/path/:id", handler)
r.DELETE("/path/*any", handler)
```
- 支持路径参数：`/users/:id` → `c.Param("id")`
- 支持通配：`/assets/*filepath` → `c.Param("filepath")`

### 中间件
**ZDEM** 采用洋葱模型中间件设计，支持全局中间件和路由级中间件。

#### 使用内置中间件
```go
// 全局使用
r.Use(zdem.Logger())
r.Use(zdem.Recovery())

// 开启跨域支持 (最新升级，支持自定义 Header)
r.Use(zdem.CORS()) 
```

#### 自定义中间件 (Advanced)
你可以轻松编写自己的中间件，例如鉴权、限流等。

```go
func AuthMiddleware() zdem.HandlerFunc {
    return func(c *zdem.Context) {
        token := c.Req.Header.Get("Authorization")
        if token != "secret" {
            c.Json(401, zdem.H{"error": "Unauthorized"})
            // 不调用 c.Next() 即可拦截请求
            return 
        }
        // 放行
        c.Next()
    }
}

// 使用
r.GET("/secret", AuthMiddleware(), func(c *zdem.Context){
    c.String(200, "Secret Data")
})
```

更多自定义中间件示例请参考 [example/custom_middleware/main.go](example/custom_middleware/main.go)。

## 开发者指南

如果你想深入理解 ZDEM 的内部实现，或者参与贡献，请阅读 [DEVELOPER_GUIDE.md](docs/DEVELOPER_GUIDE.md)。我们将带你从源码层面剖析框架的每一个细节。

## 目录结构
- `zdem.go`: 框架入口，Engine 定义
- `router.go`: 路由分发逻辑
- `context.go`: HTTP 上下文封装
- `middleware.go`: 内置中间件实现
- `trie.go`: 路由树算法
- `db.go` & `orm.go`: 数据库支持

---
**Happy Coding with ZDEM!**
