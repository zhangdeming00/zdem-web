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

		// 1. 请求进来时打印 (Before)
		if GlobalConfig.Debug {
			reqLog := fmt.Sprintf("[ZDEM-HTTP-IN] %s %s", c.Method, c.Path)
			// 打印 Query 参数
			if len(c.Req.URL.Query()) > 0 {
				reqLog += fmt.Sprintf(" | Query: %v", c.Req.URL.Query())
			}
			// 打印 Body 参数 (JSON)
			if c.JSONBody != nil {
				reqLog += fmt.Sprintf(" | Body: %v", c.JSONBody)
			}
			// 使用内部方法跳过 Caller 显示，避免暴露 middleware.go
			if msg := DefaultLogger.formatLog(INFO, -1, "%s", reqLog); msg != "" {
				DefaultLogger.logger.Println(msg)
			}
		}

		c.Next()

		// 2. 请求结束时打印 (After)
		cost := time.Since(start)
		logStr := fmt.Sprintf("[ZDEM-HTTP-OUT] %s %s | %d | %s", c.Method, c.Path, c.StatusCode, cost)

		// 如果在处理过程中解析了 JSON，补打一下 Body
		if GlobalConfig.Debug && c.JSONBody != nil {
			logStr += fmt.Sprintf(" | Body: %v", c.JSONBody)
		}

		// 使用内部方法跳过 Caller 显示，避免暴露 middleware.go
		if msg := DefaultLogger.formatLog(INFO, -1, "%s", logStr); msg != "" {
			DefaultLogger.logger.Println(msg)
		}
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

// CORS 跨域中间件
func CORS() HandlerFunc {
	return func(c *Context) {
		origin := c.Req.Header.Get("Origin")
		// 如果没有 Origin 头，说明不是跨域请求，或者可以默认为 *
		if origin == "" {
		}

		if origin != "" {
			c.SetHeader("Access-Control-Allow-Origin", origin)
			c.SetHeader("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS, PATCH")
			// 允许前端请求的所有 Header
			if headers := c.Req.Header.Get("Access-Control-Request-Headers"); headers != "" {
				c.SetHeader("Access-Control-Allow-Headers", headers)
			} else {
				c.SetHeader("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With, X-Token")
			}
			c.SetHeader("Access-Control-Allow-Credentials", "true")
			c.SetHeader("Access-Control-Max-Age", "86400")
		}

		if c.Method == "OPTIONS" {
			// OPTIONS 请求必须返回 204 No Content 或者 200 OK
			// 并且必须包含上述 Header
			c.Status(http.StatusNoContent)
			return // 中止后续处理
		}

		c.Next()
	}
}
