# zdem — 轻量 Go Web 框架（库模式）

一个“麻雀虽小，五脏俱全”的 Go Web 框架库：提供 Trie 路由、中间件链路、请求上下文、原生 SQL（MySQL）封装，适合用于快速开发你自己的 Web 项目。

## 特性
- 基于 Trie 的路由匹配，支持 `:param` 与 `*splat`
- 中间件链式执行（日志、请求前校验等）
- 便捷的 `GET/POST/PUT/DELETE` 路由注册
- `Context` 封装常见请求读取与响应输出（Query/Form/JSON）
- 数据库使用 `database/sql`，原生 SQL 操作 MySQL
- 内置一个完整的用户 CRUD 示例及前端页面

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
- 示例（日志、参数与 JSON 字段校验）：`zdem/middleware.go:10`、`zdem/middleware.go:20`、`zdem/middleware.go:33`
  ```go
  r.Use(zdem.Logger())
  r.POST("/api/users", zdem.RequireJSONFields("name", "email"), createUser)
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


## 最小使用示例
```go
package main

import (
  "net/http"
  "gitee.com/zhang-deming-666/zdem"
)

func main() {
  r := zdem.New()
  r.Use(zdem.Logger())

  dsn := "user:pass@tcp(127.0.0.1:3306)/mydb?parseTime=true&charset=utf8mb4&loc=Local"
  if err := zdem.InitMySQL(dsn); err != nil { panic(err) }

  api := r.Group("/api")
  users := api.Group("/users")

  users.GET("/", func(c *zdem.Context) {
    rows, err := zdem.GlobalDB.Query("SELECT id,name,email FROM users ORDER BY id DESC")
    if err != nil { c.Json(500, zdem.H{"error": err.Error()}); return }
    defer rows.Close()
    var list []zdem.H
    for rows.Next() {
      var id int; var name, email string
      if err := rows.Scan(&id,&name,&email); err != nil { c.Json(500, zdem.H{"error": err.Error()}); return }
      list = append(list, zdem.H{"id": id, "name": name, "email": email})
    }
    c.Json(200, zdem.H{"data": list})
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
- 错误恢复中间件（Recover）：捕获 panic 返回 500
- CORS 中间件：允许跨域访问
- 配置文件：将 DSN 等配置抽离到环境或配置加载模块