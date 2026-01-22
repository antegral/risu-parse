package common

import (
	"encoding/binary"
	"sort"
	"strings"
	"time"
)

// timestampKeyNames contains key names that should be treated as timestamps
var timestampKeyNames = []string{
	"modification_date",
	"creation_date",
	"created_at",
	"modified_at",
	"updated_at",
	"timestamp",
	"date_created",
	"date_modified",
}

// isTimestampKey checks if the key name indicates a timestamp field
func isTimestampKey(key string) bool {
	lowerKey := strings.ToLower(key)
	for _, name := range timestampKeyNames {
		if lowerKey == name || strings.HasSuffix(lowerKey, "_"+name) {
			return true
		}
	}
	return false
}

// formatTimestamp converts a Unix timestamp (seconds or milliseconds) to a human-readable local time string
func formatTimestamp(value float64) string {
	var t time.Time

	// Detect if value is in seconds or milliseconds
	// 10-digit: seconds (1000000000 to 9999999999 ~ 2001 to 2286)
	// 13-digit: milliseconds (1000000000000 to 9999999999999)
	if value >= 1e12 {
		// Milliseconds
		t = time.UnixMilli(int64(value))
	} else if value >= 1e9 {
		// Seconds
		t = time.Unix(int64(value), 0)
	} else {
		// Not a valid timestamp range, return empty
		return ""
	}

	return t.Local().Format("2006-01-02 15:04:05")
}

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

// TimestampValue holds both raw and formatted timestamp values
type TimestampValue struct {
	Raw       float64
	Formatted string
}

// TreeNode represents a node in the parsed data tree for TUI visualization
type TreeNode struct {
	Key       string
	Value     interface{}
	Children  []*TreeNode
	Type      string // "object", "array", "string", "number", "bool", "binary", "null", "timestamp"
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
		// Sort keys for consistent ordering
		keys := make([]string, 0, len(v))
		for key := range v {
			keys = append(keys, key)
		}
		sort.Strings(keys)

		for _, key := range keys {
			val := v[key]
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
		// Check if this is a timestamp field
		if isTimestampKey(key) {
			formatted := formatTimestamp(v)
			if formatted != "" {
				// Store both original and formatted value
				return NewTreeNode(key, TimestampValue{Raw: v, Formatted: formatted}, "timestamp")
			}
		}
		return NewTreeNode(key, v, "number")
	case int:
		fv := float64(v)
		if isTimestampKey(key) {
			formatted := formatTimestamp(fv)
			if formatted != "" {
				return NewTreeNode(key, TimestampValue{Raw: fv, Formatted: formatted}, "timestamp")
			}
		}
		return NewTreeNode(key, fv, "number")
	case int64:
		fv := float64(v)
		if isTimestampKey(key) {
			formatted := formatTimestamp(fv)
			if formatted != "" {
				return NewTreeNode(key, TimestampValue{Raw: fv, Formatted: formatted}, "timestamp")
			}
		}
		return NewTreeNode(key, fv, "number")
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
