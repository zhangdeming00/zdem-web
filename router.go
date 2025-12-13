// 路由模块：基于 Trie 树实现高效的路径匹配
package zdem

import (
	"fmt"
	"net/http"
	"sort"
	"strings"
)

// router 结构体
type router struct {
	roots    map[string]*node       // 存储每种请求方式的 Trie 树根节点 (GET, POST 分别有不同的树)
	handlers map[string]HandlerFunc // 存储路由对应的 Handler
}

// newRouter 初始化路由管理器
func newRouter() *router {
	return &router{
		roots:    make(map[string]*node),
		handlers: make(map[string]HandlerFunc),
	}
}

// parsePattern 将路径模板拆分为片段
// 注意：遇到 *splat 后续片段视为一体
func parsePattern(pattern string) []string {
	vs := strings.Split(pattern, "/")
	parts := make([]string, 0)
	for _, item := range vs {
		if item == "" {
			continue
		}
		parts = append(parts, item)
		// 如果遇到 *，后面的都不用切分了，直接当做一个整体
		if item[0] == '*' {
			break
		}
	}
	return parts
}

// addRoute 将路由注册到对应方法的 Trie 树，并保存处理器
func (r *router) addRoute(method string, pattern string, handler HandlerFunc) {
	parts := parsePattern(pattern)

	key := method + "-" + pattern
	_, ok := r.roots[method]
	if !ok {
		r.roots[method] = &node{}
	}
	r.roots[method].insert(pattern, parts, 0)
	r.handlers[key] = handler

	// 打印注册信息（当 Debug 开启时）
	if GlobalConfig.Debug {
		fmt.Printf("[ZDEM-ROUTE] %-6s %s\n", method, pattern)
	}
}

// getRoute 在 Trie 中查找与请求路径匹配的节点，并解析参数
func (r *router) getRoute(method string, path string) (*node, map[string]string) {
	searchParts := parsePattern(path)
	params := make(map[string]string)

	root, ok := r.roots[method]
	if !ok {
		return nil, nil
	}

	n := root.search(searchParts, 0)

	if n != nil {
		parts := parsePattern(n.pattern)
		for index, part := range parts {
			if part[0] == ':' {
				params[part[1:]] = searchParts[index]
			}
			if part[0] == '*' && len(part) > 1 {
				params[part[1:]] = strings.Join(searchParts[index:], "/")
				break
			}
		}
		return n, params
	}

	return nil, nil
}

// Doc 生成路由文档 HTML
func (r *router) Doc() string {
	var routes []string
	for key := range r.handlers {
		routes = append(routes, key)
	}
	sort.Strings(routes)

	html := `<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>ZDEM API Doc</title>
    <style>
        body { font-family: sans-serif; padding: 20px; background-color: #1e1e1e; color: #d4d4d4; }
        h1 { color: #569cd6; }
        table { border-collapse: collapse; width: 100%; max-width: 800px; margin-top: 20px; background-color: #252526; }
        th, td { border: 1px solid #3c3c3c; padding: 12px; text-align: left; }
        th { background-color: #333333; color: #d4d4d4; }
        tr:hover { background-color: #2a2d2e; }
        .GET { color: #4ec9b0; font-weight: bold; }
        .POST { color: #569cd6; font-weight: bold; }
        .PUT { color: #dcdcaa; font-weight: bold; }
        .DELETE { color: #ce9178; font-weight: bold; }
    </style>
</head>
<body>
    <h1>ZDEM API Routes</h1>
    <table>
        <tr><th width="100">Method</th><th>Path</th></tr>`

	for _, route := range routes {
		parts := strings.SplitN(route, "-", 2)
		method := parts[0]
		path := parts[1]
		html += fmt.Sprintf("<tr><td class='%s'>%s</td><td>%s</td></tr>", method, method, path)
	}
	html += "</table></body></html>"
	return html
}

// handle 执行匹配到的路由处理器，否则返回 404
func (r *router) handle(c *Context) {
	n, params := r.getRoute(c.Method, c.Path)
	if n != nil {
		c.Params = params
		key := c.Method + "-" + n.pattern
		r.handlers[key](c)
	} else {
		c.String(http.StatusNotFound, "404 NOT FOUND: %s\n", c.Path)
	}
}
