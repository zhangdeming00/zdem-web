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

## 扩展建议
- 错误恢复中间件（Recover）：捕获 panic 返回 500
- CORS 中间件：允许跨域访问
- 事务支持：为 `DB` 增加 `Begin/Commit/Rollback`
- 配置文件：将 DSN 等配置抽离到环境或配置加载模块

---
以上内容与代码注释配套，可直接阅读源码并运行示例快速上手。若你需要我补充更多中间件（例如 CORS、Recover）、或添加更详细的教学说明，告诉我即可。

## 上传到 GitHub 的文件
- 必须包含：
  - `go.mod`、`main.go`
  - `zdem/` 全部源代码（框架核心）
  - `app/` 全部源代码（初始化、配置、路由、接口实现）
  - `public/index.html`（示例页面，可选）
  - `README.md`（使用说明）
  - `app.conf`（示例配置，含 `mysql_dsn`）
- 建议忽略：
  - 二进制与临时文件：`*.exe`、`*.log`、`*.tmp`
  - IDE 工程文件：根据你的 IDE 选择性忽略

## 详细使用指南（面向第三方）

### 安装与启动
- 克隆仓库并进入目录
- 配置 `app.conf` 中的 `mysql_dsn`
- 启动：
  - `go run .` 或 `go build -o zdem.exe && ./zdem.exe`
- 访问：`http://localhost:9111/`

### 目录结构与职责
- `zdem/`：框架层（路由、中间件、上下文、数据库封装）
- `app/`：应用层（初始化、配置、路由注册、接口实现）
  - `app/bootstrap.go`：应用初始化（读取配置、连接数据库、示例建表）
  - `app/config.go`：配置加载（`app.conf`）
  - `app/routes.go`：集中路由注册，支持路由分组（`RouterGroup`）
  - `app/handlers/`：按领域拆分的接口目录（例如 `users.go`）
- `main.go`：仅负责创建引擎、初始化、注册路由、启动服务

### 配置文件（app.conf）
- 格式：`key=value`，支持注释行以 `#` 或 `;` 开头
- 示例：
  ```
  mysql_dsn=root:password@tcp(127.0.0.1:3306)/zdem?parseTime=true&charset=utf8mb4&loc=Local
  ```
- 读取方法：`app/config.go:1` 的 `LoadConfig(path)`，应用初始化位置：`app/bootstrap.go:1`

### 路由分组（类似 Spring Boot 的模块化）
- 定义与使用：
  - `RouterGroup` 定义位置：`zdem/zdem.go:31`
  - 在 `app/routes.go:9` 中：
    ```go
    api := r.Group("/api")
    users := api.Group("/users")
    users.GET("/", handlers.ListUsers)
    users.POST("/", zdem.RequireJSONFields("name","email"), handlers.CreateUser)
    users.PUT("/:id", zdem.RequireJSONFields("name","email"), handlers.UpdateUser)
    users.DELETE("/:id", handlers.DeleteUser)
    ```
- 新增领域（例如 products）：
  - 新建 `app/handlers/products.go`，实现 `ListProducts/CreateProduct/UpdateProduct/DeleteProduct`
  - 在 `app/routes.go`：
    ```go
    products := api.Group("/products")
    products.GET("/", handlers.ListProducts)
    products.POST("/", zdem.RequireJSONFields("name","price"), handlers.CreateProduct)
    products.PUT("/:id", zdem.RequireJSONFields("name","price"), handlers.UpdateProduct)
    products.DELETE("/:id", handlers.DeleteProduct)
    ```

### 写接口（示例模板）
```go
// app/handlers/products.go
package handlers

import (
  "net/http"
  "strconv"
  "zdem-web/zdem"
)

func ListProducts(c *zdem.Context) {
  rows, err := zdem.GlobalDB.Query("SELECT id,name,price FROM products ORDER BY id DESC")
  if err != nil { c.Json(http.StatusInternalServerError, zdem.H{"error": err.Error()}); return }
  defer rows.Close()
  var list []zdem.H
  for rows.Next() {
    var id int; var name string; var price float64
    if err := rows.Scan(&id, &name, &price); err != nil { c.Json(http.StatusInternalServerError, zdem.H{"error": err.Error()}); return }
    list = append(list, zdem.H{"id": id, "name": name, "price": price})
  }
  c.Json(http.StatusOK, zdem.H{"data": list})
}

func CreateProduct(c *zdem.Context) {
  m, _ := c.JSONMap(); name := m["name"].(string); price := m["price"].(float64)
  res, err := zdem.GlobalDB.Exec("INSERT INTO products(name,price) VALUES(?,?)", name, price)
  if err != nil { c.Json(http.StatusInternalServerError, zdem.H{"error": err.Error()}); return }
  id, _ := res.LastInsertId(); c.Json(http.StatusOK, zdem.H{"id": id})
}

func UpdateProduct(c *zdem.Context) {
  id, _ := strconv.Atoi(c.Param("id")); m, _ := c.JSONMap(); name := m["name"].(string); price := m["price"].(float64)
  _, err := zdem.GlobalDB.Exec("UPDATE products SET name=?, price=? WHERE id=?", name, price, id)
  if err != nil { c.Json(http.StatusInternalServerError, zdem.H{"error": err.Error()}); return }
  c.Json(http.StatusOK, zdem.H{"ok": true})
}

func DeleteProduct(c *zdem.Context) {
  id, _ := strconv.Atoi(c.Param("id"))
  _, err := zdem.GlobalDB.Exec("DELETE FROM products WHERE id=?", id)
  if err != nil { c.Json(http.StatusInternalServerError, zdem.H{"error": err.Error()}); return }
  c.Json(http.StatusOK, zdem.H{"ok": true})
}
```

### 常见问题（面向使用者）
- 配置未生效：确认 `app.conf` 在根目录，键为 `mysql_dsn`
- MySQL 连接失败：检查 DSN、数据库是否存在、账号权限、网络连通
- 端口占用：在 `main.go:1` 修改 `r.Run(":9111")`
- 路由 404：确认方法与路径一致；分组下路径实际效果为 `/<group>/<subgroup>/<path>`
