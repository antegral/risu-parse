// Package tui provides terminal user interface using Bubbletea
package tui

import (
	"fmt"
	"strings"

	"github.com/antegral/risu-parser/pkg/common"
)

// FlatNode represents a flattened tree node for display
type FlatNode struct {
	Node  *common.TreeNode
	Index int
}

// FlattenTree flattens a tree into a list of visible nodes
func FlattenTree(root *common.TreeNode) []FlatNode {
	nodes := make([]FlatNode, 0)
	flattenRecursive(root, &nodes, 0)
	return nodes
}

func flattenRecursive(node *common.TreeNode, nodes *[]FlatNode, index int) int {
	*nodes = append(*nodes, FlatNode{Node: node, Index: index})
	currentIndex := index

	if !node.Collapsed {
		for _, child := range node.Children {
			currentIndex++
			currentIndex = flattenRecursive(child, nodes, currentIndex)
		}
	}

	return currentIndex
}

// RenderNode renders a tree node as a string
func RenderNode(node *common.TreeNode, selected bool, width int) string {
	indent := strings.Repeat("  ", node.Depth)
	prefix := ""
	valueStr := ""

	// Determine prefix based on node type and collapse state
	if len(node.Children) > 0 {
		if node.Collapsed {
			prefix = "▶ "
		} else {
			prefix = "▼ "
		}
	} else {
		prefix = "  "
	}

	// Format value based on type
	switch node.Type {
	case "object":
		if node.Collapsed && len(node.Children) > 0 {
			valueStr = fmt.Sprintf("{...} (%d items)", len(node.Children))
		} else {
			valueStr = fmt.Sprintf("{} (%d items)", len(node.Children))
		}
	case "array":
		if node.Collapsed && len(node.Children) > 0 {
			valueStr = fmt.Sprintf("[...] (%d items)", len(node.Children))
		} else {
			valueStr = fmt.Sprintf("[] (%d items)", len(node.Children))
		}
	case "string":
		s := fmt.Sprintf("%v", node.Value)
		if len(s) > 50 {
			s = s[:47] + "..."
		}
		// Escape newlines
		s = strings.ReplaceAll(s, "\n", "\\n")
		s = strings.ReplaceAll(s, "\r", "\\r")
		s = strings.ReplaceAll(s, "\t", "\\t")
		valueStr = fmt.Sprintf(`"%s"`, s)
	case "number":
		valueStr = fmt.Sprintf("%v", node.Value)
	case "timestamp":
		if ts, ok := node.Value.(common.TimestampValue); ok {
			valueStr = ts.Formatted
		} else {
			valueStr = fmt.Sprintf("%v", node.Value)
		}
	case "bool":
		valueStr = fmt.Sprintf("%v", node.Value)
	case "binary":
		if b, ok := node.Value.([]byte); ok {
			valueStr = fmt.Sprintf("<binary: %d bytes>", len(b))
		} else {
			valueStr = "<binary>"
		}
	case "null":
		valueStr = "null"
	default:
		valueStr = fmt.Sprintf("%v", node.Value)
	}

	line := fmt.Sprintf("%s%s%s: %s", indent, prefix, node.Key, valueStr)

	// Truncate if too long
	if len(line) > width-2 {
		line = line[:width-5] + "..."
	}

	if selected {
		return fmt.Sprintf("→ %s", line)
	}
	return fmt.Sprintf("  %s", line)
}

// GetNodeTypeIcon returns an icon for the node type
func GetNodeTypeIcon(nodeType string) string {
	switch nodeType {
	case "object":
		return "📦"
	case "array":
		return "📋"
	case "string":
		return "📝"
	case "number":
		return "🔢"
	case "timestamp":
		return "🕐"
	case "bool":
		return "✓"
	case "binary":
		return "📎"
	case "null":
		return "∅"
	default:
		return "•"
	}
}

// FormatValuePreview returns a preview of the value for the detail panel
func FormatValuePreview(node *common.TreeNode, maxLines int) []string {
	lines := make([]string, 0)

	lines = append(lines, fmt.Sprintf("Key: %s", node.Key))
	lines = append(lines, fmt.Sprintf("Type: %s %s", GetNodeTypeIcon(node.Type), node.Type))

	if len(node.Children) > 0 {
		lines = append(lines, fmt.Sprintf("Children: %d", len(node.Children)))
	}

	lines = append(lines, "")
	lines = append(lines, "Value: (press 'v' for full view)")

	switch node.Type {
	case "string":
		s := fmt.Sprintf("%v", node.Value)
		// Split into lines
		valueLines := strings.Split(s, "\n")
		for i, line := range valueLines {
			if i >= maxLines-len(lines)-1 {
				lines = append(lines, "  ...")
				break
			}
			if len(line) > 80 {
				line = line[:77] + "..."
			}
			lines = append(lines, "  "+line)
		}
	case "binary":
		if b, ok := node.Value.([]byte); ok {
			lines = append(lines, fmt.Sprintf("  Size: %d bytes", len(b)))
			// Show hex preview
			hexPreview := make([]string, 0)
			for i := 0; i < len(b) && i < 64; i++ {
				hexPreview = append(hexPreview, fmt.Sprintf("%02X", b[i]))
				if (i+1)%16 == 0 {
					lines = append(lines, "  "+strings.Join(hexPreview, " "))
					hexPreview = make([]string, 0)
				}
			}
			if len(hexPreview) > 0 {
				lines = append(lines, "  "+strings.Join(hexPreview, " "))
			}
			if len(b) > 64 {
				lines = append(lines, "  ...")
			}
		}
	case "timestamp":
		if ts, ok := node.Value.(common.TimestampValue); ok {
			lines = append(lines, fmt.Sprintf("  Formatted: %s", ts.Formatted))
			lines = append(lines, fmt.Sprintf("  Raw value: %v", ts.Raw))
		} else {
			lines = append(lines, fmt.Sprintf("  %v", node.Value))
		}
	case "object", "array":
		if node.Collapsed {
			lines = append(lines, "  (Press Enter to expand)")
		} else {
			lines = append(lines, "  (Expanded)")
		}
		// List children
		for i, child := range node.Children {
			if i >= maxLines-len(lines)-1 {
				lines = append(lines, fmt.Sprintf("  ... and %d more", len(node.Children)-i))
				break
			}
			childType := GetNodeTypeIcon(child.Type)
			lines = append(lines, fmt.Sprintf("  %s %s", childType, child.Key))
		}
	default:
		lines = append(lines, fmt.Sprintf("  %v", node.Value))
	}

	return lines
}

// getClipboardContent returns the raw value content for clipboard copying
func getClipboardContent(node *common.TreeNode) string {
	switch node.Type {
	case "string":
		return fmt.Sprintf("%v", node.Value)
	case "timestamp":
		if ts, ok := node.Value.(common.TimestampValue); ok {
			return fmt.Sprintf("%s (raw: %v)", ts.Formatted, ts.Raw)
		}
		return fmt.Sprintf("%v", node.Value)
	case "binary":
		if data, ok := node.Value.([]byte); ok {
			var b strings.Builder
			for i := 0; i < len(data); i += 16 {
				for j := 0; j < 16 && i+j < len(data); j++ {
					b.WriteString(fmt.Sprintf("%02X ", data[i+j]))
				}
				b.WriteString("\n")
			}
			return b.String()
		}
		return ""
	case "object", "array":
		var b strings.Builder
		for i, child := range node.Children {
			childType := GetNodeTypeIcon(child.Type)
			b.WriteString(fmt.Sprintf("[%d] %s %s", i, childType, child.Key))
			switch child.Type {
			case "string":
				s := fmt.Sprintf("%v", child.Value)
				s = strings.ReplaceAll(s, "\n", "\\n")
				b.WriteString(fmt.Sprintf(": \"%s\"", s))
			case "timestamp":
				if ts, ok := child.Value.(common.TimestampValue); ok {
					b.WriteString(fmt.Sprintf(": %s", ts.Formatted))
				} else {
					b.WriteString(fmt.Sprintf(": %v", child.Value))
				}
			case "number", "bool":
				b.WriteString(fmt.Sprintf(": %v", child.Value))
			case "null":
				b.WriteString(": null")
			case "object":
				b.WriteString(fmt.Sprintf(" {...} (%d items)", len(child.Children)))
			case "array":
				b.WriteString(fmt.Sprintf(" [...] (%d items)", len(child.Children)))
			}
			b.WriteString("\n")
		}
		return b.String()
	default:
		return fmt.Sprintf("%v", node.Value)
	}
}

// FormatFullValue returns the complete value without truncation for full view mode
func FormatFullValue(node *common.TreeNode) string {
	var b strings.Builder

	b.WriteString(fmt.Sprintf("Key: %s\n", node.Key))
	b.WriteString(fmt.Sprintf("Type: %s %s\n", GetNodeTypeIcon(node.Type), node.Type))

	if len(node.Children) > 0 {
		b.WriteString(fmt.Sprintf("Children: %d\n", len(node.Children)))
	}

	b.WriteString("\n")
	b.WriteString("═══════════════════════════════════════════════════════════════════════════════\n")
	b.WriteString("Value:\n")
	b.WriteString("═══════════════════════════════════════════════════════════════════════════════\n\n")

	switch node.Type {
	case "string":
		s := fmt.Sprintf("%v", node.Value)
		b.WriteString(s)
	case "timestamp":
		if ts, ok := node.Value.(common.TimestampValue); ok {
			b.WriteString(fmt.Sprintf("Formatted: %s\n", ts.Formatted))
			b.WriteString(fmt.Sprintf("Raw value: %v\n", ts.Raw))
		} else {
			b.WriteString(fmt.Sprintf("%v", node.Value))
		}
	case "binary":
		if data, ok := node.Value.([]byte); ok {
			b.WriteString(fmt.Sprintf("Size: %d bytes\n\n", len(data)))
			// Full hex dump
			for i := 0; i < len(data); i += 16 {
				// Offset
				b.WriteString(fmt.Sprintf("%08X  ", i))
				// Hex bytes
				for j := 0; j < 16; j++ {
					if i+j < len(data) {
						b.WriteString(fmt.Sprintf("%02X ", data[i+j]))
					} else {
						b.WriteString("   ")
					}
					if j == 7 {
						b.WriteString(" ")
					}
				}
				// ASCII representation
				b.WriteString(" |")
				for j := 0; j < 16 && i+j < len(data); j++ {
					c := data[i+j]
					if c >= 32 && c <= 126 {
						b.WriteByte(c)
					} else {
						b.WriteByte('.')
					}
				}
				b.WriteString("|\n")
			}
		}
	case "object", "array":
		b.WriteString("Children:\n\n")
		for i, child := range node.Children {
			childType := GetNodeTypeIcon(child.Type)
			b.WriteString(fmt.Sprintf("  [%d] %s %s", i, childType, child.Key))
			// Show inline value for simple types
			switch child.Type {
			case "string":
				s := fmt.Sprintf("%v", child.Value)
				if len(s) > 60 {
					s = s[:57] + "..."
				}
				s = strings.ReplaceAll(s, "\n", "\\n")
				b.WriteString(fmt.Sprintf(": \"%s\"", s))
			case "timestamp":
				if ts, ok := child.Value.(common.TimestampValue); ok {
					b.WriteString(fmt.Sprintf(": %s", ts.Formatted))
				} else {
					b.WriteString(fmt.Sprintf(": %v", child.Value))
				}
			case "number", "bool":
				b.WriteString(fmt.Sprintf(": %v", child.Value))
			case "null":
				b.WriteString(": null")
			case "object":
				b.WriteString(fmt.Sprintf(" {...} (%d items)", len(child.Children)))
			case "array":
				b.WriteString(fmt.Sprintf(" [...] (%d items)", len(child.Children)))
			}
			b.WriteString("\n")
		}
	default:
		b.WriteString(fmt.Sprintf("%v", node.Value))
	}

	return b.String()
}
