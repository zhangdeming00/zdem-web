// Context 模块：封装一次 HTTP 请求的上下文与链路控制
package zdem

import (
    "bytes"
    "encoding/json"
    "fmt"
    "io"
    "net/http"
)

// H 用于快速构造 JSON 响应的键值对
type H map[string]interface{}

// Context 承载一次请求的数据与行为
// 说明：handlers + index 组合实现中间件执行序
type Context struct {
    Writer     http.ResponseWriter
    Req        *http.Request
    Path       string
    Method     string
    StatusCode int
    Params     map[string]string
    handlers   []HandlerFunc
    index      int
    BodyBytes  []byte
    JSONBody   map[string]interface{}
}

// NewContext 创建 Context 并初始化必要字段
func NewContext(w http.ResponseWriter, req *http.Request) *Context {
    return &Context{
        Writer: w,
        Req:    req,
        Path:   req.URL.Path,
        Method: req.Method,
        index:  -1, // 首次 Next() 会调用 handlers[0]
    }
}

// PostForm 读取表单字段（适用于 x-www-form-urlencoded / multipart）
func (c *Context) PostForm(key string) string {
    return c.Req.FormValue(key)
}

// Query 读取 URL 查询参数
func (c *Context) Query(key string) string {
    return c.Req.URL.Query().Get(key)
}

// Status 设置响应状态码
func (c *Context) Status(code int) {
    c.StatusCode = code
    c.Writer.WriteHeader(code)
}

// SetHeader 设置响应头部
func (c *Context) SetHeader(key string, value string) {
    c.Writer.Header().Set(key, value)
}

// String 以纯文本形式响应
func (c *Context) String(code int, format string, values ...interface{}) {
    c.SetHeader("Content-Type", "text/plain")
    c.Status(code)
    c.Writer.Write([]byte(fmt.Sprintf(format, values...)))
}

// Json 以 JSON 形式响应（自动序列化）
func (c *Context) Json(code int, obj interface{}) {
    c.SetHeader("Content-Type", "application/json")
    c.Status(code)
    encoder := json.NewEncoder(c.Writer)
    err := encoder.Encode(obj)
    if err != nil {
        http.Error(c.Writer, err.Error(), 500)
    }
}

// Param 返回路由参数（如 /users/:id 中的 id）
func (c *Context) Param(key string) string {
    if c.Params == nil {
        return ""
    }
    return c.Params[key]
}

// Next 进入下一个中间件/处理器；不调用则中断链路
func (c *Context) Next() {
    c.index++
    if c.index < len(c.handlers) {
        c.handlers[c.index](c)
    }
}

// cacheBody 读取并缓存请求体，避免重复读取导致 EOF
func (c *Context) cacheBody() error {
    if c.BodyBytes != nil {
        return nil
    }
    b, err := io.ReadAll(c.Req.Body)
    if err != nil {
        return err
    }
    c.BodyBytes = b
    c.Req.Body = io.NopCloser(bytes.NewReader(b))
    return nil
}

// BindJSON 将请求体 JSON 绑定到结构体/Map
func (c *Context) BindJSON(v interface{}) error {
    if err := c.cacheBody(); err != nil {
        return err
    }
    dec := json.NewDecoder(bytes.NewReader(c.BodyBytes))
    return dec.Decode(v)
}

// JSONMap 快速获取 JSON 请求体的 Map 表示
func (c *Context) JSONMap() (map[string]interface{}, error) {
    if c.JSONBody != nil {
        return c.JSONBody, nil
    }
    var m map[string]interface{}
    if err := c.BindJSON(&m); err != nil {
        return nil, err
    }
    c.JSONBody = m
    return m, nil
}
