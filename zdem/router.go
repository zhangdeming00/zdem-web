// 路由模块：基于 Trie 树实现高效的路径匹配
package zdem

import (
	"net/http"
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

// 解析 Path，比如 /hello/world -> [hello, world]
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

// 添加路由
// addRoute 将路由注册到对应方法的 Trie 树，并保存处理器
func (r *router) addRoute(method string, pattern string, handler HandlerFunc) {
	parts := parsePattern(pattern)

	key := method + "-" + pattern
	// 也就是原来的 Map 还是留着存 Handler，但在存之前，先构建 Trie 树
	_, ok := r.roots[method]
	if !ok {
		r.roots[method] = &node{}
	}
	// 在 Trie 树中插入路径
	r.roots[method].insert(pattern, parts, 0)
	// 在 Map 中存储处理函数
	r.handlers[key] = handler
}

// 获取路由 (核心逻辑变化的地方！)
// 返回：找到的节点 node，解析出的参数 params
// getRoute 在 Trie 中查找与请求路径匹配的节点，并解析参数
func (r *router) getRoute(method string, path string) (*node, map[string]string) {
	searchParts := parsePattern(path)
	params := make(map[string]string)

	root, ok := r.roots[method]
	if !ok {
		return nil, nil
	}

	// 在 Trie 树中搜索
	n := root.search(searchParts, 0)

	if n != nil {
		parts := parsePattern(n.pattern)
		// 解析参数：比如定义的路由是 /hello/:name，实际请求是 /hello/zdem
		// 那么 parts[1] 是 :name，searchParts[1] 是 zdem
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

// handle 方法，接管 Engine 里的逻辑
// handle 执行匹配到的路由处理器，否则返回 404
func (r *router) handle(c *Context) {
	n, params := r.getRoute(c.Method, c.Path)
	if n != nil {
		// 将解析出来的参数放到 Context 中，以便 Handler 使用
		c.Params = params
		key := c.Method + "-" + n.pattern
		// 执行 Handler
		r.handlers[key](c)
	} else {
		c.String(http.StatusNotFound, "404 NOT FOUND: %s\n", c.Path)
	}
}
