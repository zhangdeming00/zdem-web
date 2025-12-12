// Trie 路由节点：每个路径片段一个节点，支持 :param 与 *splat
package zdem

import "strings"

type node struct {
    pattern  string  // 匹配的模板
    part     string  // 路径片段
    children []*node // 子节点
    isWild   bool    // 是否模糊匹配
}

// String 输出当前节点信息（用于调试）
func (n *node) String() string {
    return "node{pattern=" + n.pattern + ", part=" + n.part + ", isWild=" + "}"
}

// matchChild 插入时寻找满足条件的单个子节点
func (n *node) matchChild(part string) *node {
    for _, child := range n.children {
        if child.part == part || child.isWild {
            return child
        }
    }
    return nil
}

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

// insert 将一个完整的路由模板插入到 Trie 中
func (n *node) insert(pattern string, parts []string, height int) {
    if len(parts) == height {
        n.pattern = pattern
        return
    }

    part := parts[height]
    child := n.matchChild(part)
    if child == nil {
        child = &node{part: part, isWild: part[0] == ':' || part[0] == '*'}
        n.children = append(n.children, child)
    }
    child.insert(pattern, parts, height+1)
}

// search 在 Trie 中查找与请求路径片段匹配的路由节点
func (n *node) search(parts []string, height int) *node {
    if len(parts) == height || strings.HasPrefix(n.part, "*") {
        if n.pattern == "" { return nil }
        return n
    }

    part := parts[height]
    children := n.matchChildren(part)
    for _, child := range children {
        if result := child.search(parts, height+1); result != nil {
            return result
        }
    }
    return nil
}
