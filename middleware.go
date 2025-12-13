// 常用中间件示例：日志、参数/JSON 验证
package zdem

import (
	"fmt"
	"net/http"
	"time"
)

// Logger 记录请求方法、路径、响应状态与耗时
func Logger() HandlerFunc {
	return func(c *Context) {
		start := time.Now()
		c.Next()
		cost := time.Since(start)

		// 基础日志
		logStr := fmt.Sprintf("[ZDEM-HTTP] %s %s | %d | %s", c.Method, c.Path, c.StatusCode, cost)

		// Debug 模式下打印参数
		if GlobalConfig.Debug {
			// 打印 Query 参数
			if len(c.Req.URL.Query()) > 0 {
				logStr += fmt.Sprintf("\n  Query: %v", c.Req.URL.Query())
			}
			// 打印 JSON Body (如果已解析)
			if c.JSONBody != nil {
				logStr += fmt.Sprintf("\n  Body: %v", c.JSONBody)
			}
		}
		fmt.Println(logStr)
	}
}

// RequireQueryParams 校验必须的查询参数
func RequireQueryParams(params ...string) HandlerFunc {
	return func(c *Context) {
		for _, p := range params {
			if c.Query(p) == "" {
				c.Json(http.StatusBadRequest, H{"error": "missing query param", "param": p})
				return
			}
		}
		c.Next()
	}
}

// Recovery 捕获 Panic 避免服务崩溃
func Recovery() HandlerFunc {
	return func(c *Context) {
		defer func() {
			if err := recover(); err != nil {
				// 打印堆栈信息，实际生产中应该记录到文件
				fmt.Printf("[ZDEM-PANIC] %s | Error: %v\n", c.Path, err)
				c.Json(http.StatusInternalServerError, H{"error": "Internal Server Error"})
			}
		}()
		c.Next()
	}
}

// RequireJSONFields 校验 JSON 请求体中必须的字段
func RequireJSONFields(fields ...string) HandlerFunc {
	return func(c *Context) {
		m, err := c.JSONMap()
		if err != nil {
			c.Json(http.StatusBadRequest, H{"error": "invalid json"})
			return
		}
		for _, f := range fields {
			if _, ok := m[f]; !ok {
				c.Json(http.StatusBadRequest, H{"error": "missing json field", "field": f})
				return
			}
		}
		c.Next()
	}
}
