// Trie 路由节点：每个路径片段一个节点，支持 :param 与 *splat
package zdem

import "strings"

type node struct {
	pattern  string  // 匹配的模板
	part     string  // 路径片段
	children []*node // 子节点
	isWild   bool    // 是否模糊匹配
}

// 辅助方法，输出当前节点
// String 输出当前节点信息（用于调试）
func (n *node) String() string {
	return "node{pattern=" + n.pattern + ", part=" + n.part + ", isWild=" + "}"
}

// 辅助方法，插入节点的时候，寻找匹配的子节点
// matchChild 插入时寻找满足条件的单个子节点
func (n *node) matchChild(part string) *node {
	for _, child := range n.children {
		if child.part == part || child.isWild {
			return child
		}
	}
	return nil
}

// 辅助方法，搜索节点的时候，寻找匹配的子节点
// matchChildren 搜索时寻找满足条件的所有子节点
func (n *node) matchChildren(part string) []*node {
	var nodes []*node
	for _, child := range n.children {
		if child.part == part || child.isWild {
			nodes = append(nodes, child)
		}
	}
	return nodes
}

// 核心方法：插入路由
// height是当前处理的层级
// insert 将一个完整的路由模板插入到 Trie 中
func (n *node) insert(pattern string, parts []string, height int) {
	// 如果遍历完了所有的 part（到达了底层），设置 pattern 标识这是一个完整的路由
	if len(parts) == height {
		n.pattern = pattern
		return
	}

	part := parts[height]
	child := n.matchChild(part)

	// 如果没有对应的子节点，就新建一个
	if child == nil {
		child = &node{
			part:   part,
			isWild: part[0] == ':' || part[0] == '*',
		}
		n.children = append(n.children, child)
	}

	// 递归插入下一层
	child.insert(pattern, parts, height+1)
}

// search 在 Trie 中查找与请求路径片段匹配的路由节点
func (n *node) search(parts []string, height int) *node {
	// 递归终点：要么 parts 匹配完了，要么遇到 * 通配符
	if len(parts) == height || strings.HasPrefix(n.part, "*") {
		// 如果当前节点有 pattern，说明匹配到了完整的路由
		if n.pattern == "" {
			return nil
		}
		return n
	}

	part := parts[height]
	children := n.matchChildren(part)

	for _, child := range children {
		result := child.search(parts, height+1)
		if result != nil {
			return result
		}
	}
	return nil
}
