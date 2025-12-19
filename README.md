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
- 💾 **内置 ORM**: 告别繁琐的 SQL 拼接，支持链式调用 (`Where`, `Find`, `Create`)，支持 Struct 映射。
- 🔄 **事务支持**: 完美支持数据库事务 (`Begin`, `Commit`, `Rollback`)，保障数据一致性。
- 🔍 **调试友好**: 提供详细的 Debug 模式，路由、参数、SQL 执行一目了然。
- 📝 **零门槛**: 代码结构清晰，核心源码注释详细，是学习 Go Web 框架实现的最佳范本。

## 📦 快速开始

### 1. 安装
```bash
go get gitee.com/zhang-deming-666/zdem
```

### 2. 5行代码启动服务
```go
package main
import "gitee.com/zhang-deming-666/zdem"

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
- [事务管理](#5-事务控制-transaction)
- [日志系统](#日志系统-logging)
- [调试模式](#调试模式-debug)

---

## 安装
- 设置 go 代理（推荐国内）：
  - `go env -w GOPROXY=https://goproxy.cn,direct`
- 安装（推荐指定版本标签）：
  - `go get gitee.com/zhang-deming-666/zdem@v0.1.1`
- 代码引入：
  - `import "gitee.com/zhang-deming-666/zdem"`

## 目录结构
- 框架源码（库模式，位于包根）：
  - `zdem.go` 框架核心（路由注册、HTTP 入口、分组）
  - `router.go` 路由器（Trie 匹配、参数解析）
  - `trie.go` Trie 节点结构与插入/搜索
  - `context.go` 请求上下文（读取/输出、中间件驱动）
  - `middleware.go` 常用中间件示例（日志、验证）
  - `db.go` 数据库封装（MySQL）

## 核心 API

### 路由注册
- 定义：`zdem/zdem.go:44`、`zdem/zdem.go:49`、`zdem/zdem.go:54`、`zdem/zdem.go:59`
  ```go
  r.GET("/path", handler)
  r.POST("/path", middleware, handler)
  r.PUT("/path/:id", handler)
  r.DELETE("/path/*any", handler)
  ```
- 支持路径参数：`/users/:id` → `c.Param("id")`
- 支持通配：`/assets/*filepath` → `c.Param("filepath")`

### 中间件
- 全局中间件：`r.Use(mw...)`（`zdem/zdem.go:64`）
- 示例（日志、CORS、参数与 JSON 字段校验）：`zdem/middleware.go:10`、`zdem/middleware.go:20`、`zdem/middleware.go:33`
  ```go
  r.Use(zdem.Logger())
  r.Use(zdem.CORS()) // 开启跨域支持
  r.POST("/api/users", zdem.RequireJSONFields("name", "email"), createUser)
  ```

### 自定义中间件 (Advanced)
如果你需要编写自己的中间件（如鉴权、统计等），请遵循以下模板：

```go
// MyMiddleware 自定义中间件模板
func MyMiddleware() zdem.HandlerFunc {
    return func(c *zdem.Context) {
        // --- 1. 前置逻辑 (Request 前) ---
        // 例如：检查 Token
        token := c.Req.Header.Get("Authorization")
        if token == "" {
            c.Json(401, zdem.H{"error": "Unauthorized"})
            return // 🚫 拦截请求，不再往下执行
        }

        // --- 2. 传递给下一个中间件/处理器 ---
        c.Next()

        // --- 3. 后置逻辑 (Response 后) ---
        // 例如：记录耗时
        // cost := time.Since(start)
    }
}

// 使用
r.Use(MyMiddleware())
```

### 请求上下文（Context）
- 入口：`Engine.ServeHTTP` 将路由匹配结果写入 `Context` 并触发处理链 `zdem/zdem.go:79`
- 常用方法：`zdem/context.go`
  - 读取 Query：`c.Query(key)`（`zdem/context.go:45`）
  - 读取 Form：`c.PostForm(key)`（`zdem/context.go:40`）
  - 读取路径参数：`c.Param(key)`（`zdem/context.go:79`）
  - 解析 JSON：`c.JSONMap()` / `c.BindJSON(&struct)`（`zdem/context.go:118`、`zdem/context.go:109`）
  - 纯文本响应：`c.String(code, fmt, args...)`（`zdem/context.go:61`）
  - JSON 响应：`c.Json(code, obj)`（`zdem/context.go:68`）
  - 驱动链路：`c.Next()`（`zdem/context.go:87`）

### 参数读取示例
**1. 读取 Query 参数**
```go
// GET /search?q=keyword&page=1
q := c.Query("q")
page := c.Query("page")
```

**2. 读取 Form 表单**
```go
// POST /login (application/x-www-form-urlencoded)
user := c.PostForm("username")
pass := c.PostForm("password")
```

**3. 读取 Path 路径参数**
```go
// 路由: /users/:id
// 请求: /users/123
id := c.Param("id") // "123"
```

**4. 读取 JSON 请求体**
```go
// 方式一：绑定到 Map
m, _ := c.JSONMap()
name := m["name"].(string)

// 方式二：绑定到 Struct
var u User
if err := c.BindJSON(&u); err == nil {
    // 使用 u.Name
}
```

## 数据库与 ORM（重点）
### 1. 链式调用
ORM 支持 `dbs.Model(&struct).Where(...).Method()` 风格的链式调用。
- 入口：`zdem.GlobalDB.Model(&user)`
- 条件：`.Where("id = ?", 1).Where("name = ?", "zdm")`
- 操作：`.Get()`, `.Find()`, `.Create()`, `.Update()`, `.Delete()`

### 2. 定义结构体与映射
- 默认映射：结构体名 `User` -> 表 `users`，字段 `UserName` -> 列 `user_name`（驼峰转蛇形）
- 自定义映射：使用 `zdem` 标签指定列名
```go
type User struct {
    Id    int64  `zdem:"id"`          // 映射到 id 列
    Name  string `zdem:"user_name"`   // 映射到 user_name 列
    Email string `zdem:"email_addr"`  // 映射到 email_addr 列
}
```

### 3. CRUD 示例
假设你有上述 `User` 结构体：

**查询单个 (Get)**
```go
var user User
// 自动推断表名为 users，自动将结果映射到 user 字段
err := zdem.GlobalDB.Model(&user).Where("id = ?", 1).Get()
if err != nil {
    // 处理错误（如 record not found）
}
```

**查询列表 (Find)**
```go
var users []User
// 将所有 id > 0 的记录存入 users 切片
err := zdem.GlobalDB.Model(&users).Where("id > ?", 0).Find()
```

**插入 (Create)**
```go
u := User{Name: "zhang", Email: "z@example.com"}
// 自动插入数据，并将自增 ID 回填到 u.Id
err := zdem.GlobalDB.Model(&u).Create()
```

**更新 (Update)**
```go
// 方式一：更新 Map（推荐，可只更新部分字段）
zdem.GlobalDB.Model(&User{}).Where("id = ?", 1).Update(zdem.H{"user_name": "new_name"})

// 方式二：更新 Struct（全量更新非空字段，除 ID 外）
u.Name = "updated"
zdem.GlobalDB.Model(&u).Where("id = ?", 1).Update(u)
```

**删除 (Delete)**
```go
zdem.GlobalDB.Model(&User{}).Where("id = ?", 1).Delete()
```

### 4. 原生 SQL（备用方案）
如果 ORM 满足不了复杂需求，依然可以使用原生方法：
- `zdem.GlobalDB.Exec("INSERT ...")`
- `zdem.GlobalDB.Query("SELECT ...")`

### 5. 事务控制 (Transaction)
zdem 支持手动管理事务，支持在事务中使用 ORM 或原生 SQL。

```go
// 1. 开启事务
tx, err := zdem.GlobalDB.Begin()
if err != nil {
    return
}
// 建议：函数退出时回滚（Commit 后 Rollback 无效，是安全的）
defer tx.Rollback()

// 2. 在事务中执行操作
// 注意：必须使用 tx.Model 而不是 zdem.GlobalDB.Model
user := User{Name: "transaction_user"}
if err := tx.Model(&user).Create(); err != nil {
    return // 触发 defer Rollback
}

// 也可以在事务中执行原生 SQL
if _, err := tx.Exec("UPDATE users SET name=? WHERE id=?", "new_name", 1); err != nil {
    return
}

// 3. 提交事务
if err := tx.Commit(); err != nil {
    return
}
```


### 6. 高级查询 (Advanced)
zdem 支持更复杂的 SQL 查询场景，如连表查询、分页、排序等。

```go
type OrderList struct {
    Id         int64  `db:"id"`
    Name       string `db:"name"`        // 来自 course_user 表
    PeriodName string `db:"period_name"` // 来自 period 表
}

// 1. 构建查询
md := zdem.GlobalDB.Table("course_order") // 手动指定表名
md.LeftJoin("course_user", "course_user", "course_order.cuser_id = course_user.id")
md.LeftJoin("period", "period", "course_order.period_id = period.id")

// 2. 选择需要的字段 (注意处理别名)
md.Select("course_order.*, course_user.name as name, period.period_name as period_name")

// 3. 动态添加条件
if managerId > 0 {
    md.And("course_order.audit_manager_id = ?", managerId)
}
if len(pin.Name) > 0 {
    md.And("course_user.name like ?", "%"+pin.Name+"%")
}

// 4. 获取总数
count, _ := md.Count()

// 5. 执行分页查询
rows, err := md.OrderBy("created_time desc").Page(pin.PageSize, pin.PageNo).ModelRows()
if err != nil {
    return
}
defer rows.Close()

// 6. 扫描结果 (支持直接 Scan 到 Struct)
list := make([]OrderList, 0)
for rows.Next() {
    var item OrderList
    // 直接 Scan 进结构体，无需手动列出所有字段！
    if err := rows.Scan(&item); err != nil {
        return
    }
    list = append(list, item)
}
```

## 日志系统 (Logging)
zdem 提供了一个全局的日志模块，支持分级日志、颜色高亮、调用位置记录和时间戳。

```go
// 1. 设置运行模式（推荐）
// DebugMode: 开启详细日志，级别 DEBUG
// ReleaseMode: 仅记录关键信息，级别 INFO
zdem.SetMode(zdem.DebugMode)

// 2. 使用日志方法
zdem.Debug("This is a debug message: %v", data)
zdem.Info("Server started at port %s", port)
zdem.Warn("Potential issue detected")
zdem.Error("Database connection failed: %v", err)

// 3. 统计方法耗时
func myFunc() {
    defer zdem.TimeCost("myFunc")() // 自动计算并打印耗时
    // ...
}
```

日志输出示例：
```text
2025/12/18 16:00:00 [I] main.go:25 Server started at port 8080
2025/12/18 16:00:05 [E] db.go:102 Database connection failed: connection refused
```


## 最小使用示例
```go
package main

import (
  "gitee.com/zhang-deming-666/zdem"
)

func main() {
  // 1. 设置开发模式
  zdem.SetMode(zdem.DebugMode)

  // 2. 使用 Default 初始化 (自动包含 Logger, Recovery 中间件)
  r := zdem.Default()

  dsn := "user:pass@tcp(127.0.0.1:3306)/mydb?parseTime=true&charset=utf8mb4&loc=Local"
  if err := zdem.InitMySQL(dsn); err != nil { panic(err) }

  api := r.Group("/api")
  api.GET("/ping", func(c *zdem.Context) {
      c.Json(200, zdem.H{"message": "pong"})
  })

  if err := r.Run(":9111"); err != nil { panic(err) }
}
```

## 路由分组（类似 Spring Boot 模块化）
- 定义位置：`zdem.go`
- 用法：
  ```go
  api := r.Group("/api")
  users := api.Group("/users")
  users.GET("/", listUsers)
  users.POST("/", zdem.RequireJSONFields("name","email"), createUser)
  users.PUT("/:id", zdem.RequireJSONFields("name","email"), updateUser)
  users.DELETE("/:id", deleteUser)
  ```

## 生产级特性 (Advanced Features)

### 1. 全局异常捕获 (Recovery)
内置 `Recovery` 中间件，自动捕获 Handler 中的 panic，防止服务崩溃，并返回 500 错误。
```go
// 默认已集成在框架中，也可手动添加
r.Use(zdem.Recovery())
```

### 2. 慢查询报警 (Slow SQL)
当 SQL 执行时间超过 **500ms** 时，控制台会输出红色高亮日志，帮助快速定位性能瓶颈。
```text
[ZDEM-SLOW-SQL] 502ms | SQL: SELECT * FROM huge_table | Args: []
```

### 3. 优雅停机 (Graceful Shutdown)
支持平滑关闭服务。当接收到 `Ctrl+C` (SIGINT) 信号时，服务器会停止接收新请求，并等待当前请求处理完毕（最长等待 5 秒）后再退出。

### 4. 路由可视化文档
启动服务后，访问 `/doc` 路径，即可查看自动生成的 API 路由列表文档（HTML 表格形式）。

## 常见问题
- 安装失败：设置 `GOPROXY=https://goproxy.cn,direct`；确保仓库带版本标签（如 `v0.1.1`）
- MySQL 连接失败：检查 DSN、账号权限、数据库是否存在、网络连通
- JSON 解析报错：确保 `Content-Type: application/json`，并传入合法 JSON
- 路由 404：确认方法与路径一致；分组后的路径是前缀叠加的结果

## 调试模式 (Debug)
为了方便开发调试，zdem 提供了详细的日志开关。

### 开启方式
**方式一：环境变量（推荐）**
设置环境变量 `ZDEM_DEBUG=true`，框架启动时会自动读取并开启。
```bash
export ZDEM_DEBUG=true
# Windows PowerShell
$env:ZDEM_DEBUG="true"
```

**方式二：代码设置**
在 `zdem.New()` 之前或之后调用：
```go
zdem.SetDebug(true)
```

### 开启后的效果
开启 Debug 模式后，控制台将输出以下详细信息：

1. **路由注册信息**：启动时打印所有注册的接口路径。
   ```text
   [ZDEM-DEBUG] Route Registered: GET /api/users/
   [ZDEM-DEBUG] Route Registered: POST /api/users/
   ```

2. **请求参数日志**：接口被调用时，打印 Query、Form 或 JSON 参数。
   ```text
   [ZDEM-DEBUG] Request Params: map[name:[zhang] page:[1]]
   [ZDEM-DEBUG] Request JSON: {"name": "zhang", "email": "z@example.com"}
   ```

3. **SQL 执行日志**：操作数据库时，打印执行的 SQL 语句及参数。
   ```text
   [ZDEM-ORM] SQL: SELECT * FROM users WHERE id = ? | Args: [1]
   [ZDEM-ORM] SQL: INSERT INTO users (name, email) VALUES (?, ?) | Args: [zhang z@example.com]
   ```

## 扩展建议
- CORS 中间件：允许跨域访问
- 配置文件：将 DSN 等配置抽离到环境或配置加载模块