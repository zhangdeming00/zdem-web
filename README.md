# zdem — 轻量但完整的 Go Web 框架

一个“麻雀虽小，五脏俱全”的 Web 框架，用最少的代码提供可用的路由、中间件、请求上下文、原生 SQL 数据库访问（MySQL），以及一个可运行的用户管理 CRUD 示例。

## 特性
- 基于 Trie 的路由匹配，支持 `:param` 与 `*splat`
- 中间件链式执行（日志、请求前校验等）
- 便捷的 `GET/POST/PUT/DELETE` 路由注册
- `Context` 封装常见请求读取与响应输出（Query/Form/JSON）
- 数据库使用 `database/sql`，原生 SQL 操作 MySQL
- 内置一个完整的用户 CRUD 示例及前端页面

## 快速开始
- 1）准备 MySQL，并创建数据库（或交由程序自动创建表）：
  ```sql
  CREATE DATABASE IF NOT EXISTS zdem DEFAULT CHARACTER SET utf8mb4;
  USE zdem;
  CREATE TABLE IF NOT EXISTS users (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL
  );
  ```
- 2）设置 MySQL 连接串（可选）：
  - 环境变量：`MYSQL_DSN="root:password@tcp(127.0.0.1:3306)/zdem?parseTime=true&charset=utf8mb4&loc=Local"`
  - 若不设置，`main.go` 中使用默认 DSN（可按需修改）
- 3）启动：
  ```bash
  go run .
  ```
- 4）访问：
  - 页面：`http://localhost:9111/`（用户管理 CRUD）
  - API：`/api/users`（GET/POST/PUT/DELETE）

## 目录结构
- `zdem/` 框架源码
  - `zdem/zdem.go` 框架核心（路由注册、HTTP 入口）
  - `zdem/router.go` 路由器（Trie 匹配、参数解析）
  - `zdem/trie.go` Trie 节点结构与插入/搜索
  - `zdem/context.go` 请求上下文（读取/输出、中间件驱动）
  - `zdem/middleware.go` 常用中间件示例（日志、验证）
  - `zdem/db.go` 数据库封装（MySQL）
- `public/index.html` 示例页面
- `main.go` 示例应用（用户 CRUD 路由与初始化）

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

### 数据库（MySQL）
- 初始化全局连接：`zdem/db.go:28`
  ```go
  if err := zdem.InitMySQL(dsn); err != nil { panic(err) }
  ```
- 执行 SQL：`zdem/db.go:38`、`zdem/db.go:43`、`zdem/db.go:48`
  ```go
  // 写操作
  res, err := zdem.GlobalDB.Exec("INSERT INTO users(name,email) VALUES(?,?)", name, email)
  id, _ := res.LastInsertId()

  // 读操作
  rows, err := zdem.GlobalDB.Query("SELECT id,name,email FROM users")
  defer rows.Close()
  for rows.Next() { /* rows.Scan(&id,&name,&email) */ }
  ```
- DSN 示例：`user:pass@tcp(127.0.0.1:3306)/dbname?parseTime=true&charset=utf8mb4&loc=Local`（`zdem/db.go:18`）

## 完整示例（用户 CRUD）
- 初始化与路由：`main.go:11`
- 页面：`GET /` 读取 `public/index.html`（`main.go:37`）
- 列表：`GET /api/users`（`main.go:49`）
- 新增：`POST /api/users`（`main.go:70`）
- 更新：`PUT /api/users/:id`（`main.go:84`）
- 删除：`DELETE /api/users/:id`（`main.go:99`）

示例：
```go
r.POST("/api/users", zdem.RequireJSONFields("name", "email"), func(c *zdem.Context) {
    m, _ := c.JSONMap()
    name := m["name"].(string)
    email := m["email"].(string)
    res, err := zdem.GlobalDB.Exec("INSERT INTO users(name, email) VALUES(?, ?)", name, email)
    if err != nil { c.Json(http.StatusInternalServerError, zdem.H{"error": err.Error()}); return }
    id, _ := res.LastInsertId()
    c.Json(http.StatusOK, zdem.H{"id": id})
})
```

## 静态页面（前端）
- 入口：`public/index.html`（行 `1`）
- 功能：新增、列表、行内更新、删除（直接调用上述接口）
- 访问：`http://localhost:9111/`

## 常见问题
- MySQL 连接失败：检查 `MYSQL_DSN`、网络连通、数据库权限，或在 `main.go:18` 调整默认 DSN
- JSON 解析报错：确保 `Content-Type: application/json`，并传入合法 JSON
- 路由 404：确认方法与路径一致（示例：`PUT /api/users/:id` 与 `GET /api/users` 是不同路由）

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
