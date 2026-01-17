package common

import "encoding/binary"

// ReadU32LE reads a little-endian uint32 from data at offset
func ReadU32LE(data []byte, offset int) uint32 {
	return binary.LittleEndian.Uint32(data[offset : offset+4])
}

// ReadU32BE reads a big-endian uint32 from data at offset
func ReadU32BE(data []byte, offset int) uint32 {
	return binary.BigEndian.Uint32(data[offset : offset+4])
}

// WriteU32LE writes a uint32 in little-endian format
func WriteU32LE(value uint32) []byte {
	buf := make([]byte, 4)
	binary.LittleEndian.PutUint32(buf, value)
	return buf
}

// WriteU32BE writes a uint32 in big-endian format
func WriteU32BE(value uint32) []byte {
	buf := make([]byte, 4)
	binary.BigEndian.PutUint32(buf, value)
	return buf
}

// ParseResult represents the result of parsing any RisuAI file format
type ParseResult struct {
	Format     RisuFileFormat
	Data       interface{}
	RawData    map[string]interface{}
	Assets     map[string][]byte
	Errors     []error
	SourceFile string
}

// TreeNode represents a node in the parsed data tree for TUI visualization
type TreeNode struct {
	Key       string
	Value     interface{}
	Children  []*TreeNode
	Type      string // "object", "array", "string", "number", "bool", "binary", "null"
	Collapsed bool
	Depth     int
}

// NewTreeNode creates a new tree node
func NewTreeNode(key string, value interface{}, nodeType string) *TreeNode {
	return &TreeNode{
		Key:       key,
		Value:     value,
		Type:      nodeType,
		Children:  make([]*TreeNode, 0),
		Collapsed: true,
	}
}

// AddChild adds a child node
func (n *TreeNode) AddChild(child *TreeNode) {
	child.Depth = n.Depth + 1
	n.Children = append(n.Children, child)
}

// BuildTreeFromMap converts a map to a tree structure
func BuildTreeFromMap(data map[string]interface{}, rootName string) *TreeNode {
	root := NewTreeNode(rootName, nil, "object")
	buildTreeRecursive(root, data)
	return root
}

func buildTreeRecursive(parent *TreeNode, data interface{}) {
	switch v := data.(type) {
	case map[string]interface{}:
		for key, val := range v {
			child := createNodeFromValue(key, val)
			parent.AddChild(child)
			if child.Type == "object" || child.Type == "array" {
				buildTreeRecursive(child, val)
			}
		}
	case []interface{}:
		for i, val := range v {
			key := string(rune('0' + i))
			if i >= 10 {
				key = string([]rune{'0' + rune(i/10), '0' + rune(i%10)})
			}
			child := createNodeFromValue("["+key+"]", val)
			parent.AddChild(child)
			if child.Type == "object" || child.Type == "array" {
				buildTreeRecursive(child, val)
			}
		}
	}
}

func createNodeFromValue(key string, val interface{}) *TreeNode {
	switch v := val.(type) {
	case map[string]interface{}:
		return NewTreeNode(key, nil, "object")
	case []interface{}:
		return NewTreeNode(key, nil, "array")
	case string:
		return NewTreeNode(key, v, "string")
	case float64:
		return NewTreeNode(key, v, "number")
	case int:
		return NewTreeNode(key, float64(v), "number")
	case int64:
		return NewTreeNode(key, float64(v), "number")
	case bool:
		return NewTreeNode(key, v, "bool")
	case []byte:
		return NewTreeNode(key, v, "binary")
	case nil:
		return NewTreeNode(key, nil, "null")
	default:
		return NewTreeNode(key, v, "unknown")
	}
}
