package tui

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/aymanbagabas/go-osc52/v2"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/antegral/risu-parser/pkg/common"
	"github.com/antegral/risu-parser/pkg/parser"
)

// clearCopyMsgMsg is sent to clear the copy message after a delay
type clearCopyMsgMsg struct{}

// Styles
var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("205")).
			Background(lipgloss.Color("236")).
			Padding(0, 1)

	infoStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241"))

	selectedStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("212"))

	normalStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("252"))

	typeObjectStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("39"))

	typeArrayStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("208"))

	typeStringStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("114"))

	typeNumberStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("141"))

	typeBoolStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("167"))

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241"))

	borderStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("62"))

	detailBorderStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("63"))
)

// Nerd Font icons for different types
// Using Nerd Font symbols: https://www.nerdfonts.com/cheat-sheet
func getNerdFontIcon(nodeType string) string {
	switch nodeType {
	case "object":
		return "\uf0e8" // nf-fa-sitemap (object/structure)
	case "array":
		return "\uf03a" // nf-fa-list (list/array)
	case "string":
		return "\uf10d" // nf-fa-quote_left (string/text)
	case "number":
		return "\uf292" // nf-fa-hashtag (number)
	case "bool":
		return "\uf205" // nf-fa-toggle_on (boolean)
	case "binary":
		return "\uf471" // nf-oct-file_binary (binary data)
	case "null":
		return "\uf071" // nf-fa-exclamation_triangle (null/warning)
	default:
		return "\uf128" // nf-fa-question (unknown)
	}
}

// Model represents the TUI application state
type Model struct {
	result         *parser.ParseResult
	root           *common.TreeNode
	flatNodes      []FlatNode
	cursor         int
	offset         int
	width          int
	height         int
	showDetail     bool
	viewport       viewport.Model
	detailHeight   int
	ready          bool
	fullViewMode   bool // Full screen detail view mode
	detailViewport viewport.Model
	nerdFont       bool   // Use Nerd Font icons
	copyMessage    string // Temporary message shown after copy
}

// NewModel creates a new TUI model
func NewModel(result *parser.ParseResult, nerdFont bool) Model {
	tree := result.ToTree()

	// Expand root by default
	tree.Collapsed = false

	m := Model{
		result:       result,
		root:         tree,
		cursor:       0,
		offset:       0,
		showDetail:   true,
		detailHeight: 15,
		nerdFont:     nerdFont,
	}

	m.updateFlatNodes()
	return m
}

func (m *Model) updateFlatNodes() {
	m.flatNodes = FlattenTree(m.root)
}

// Init initializes the model
func (m Model) Init() tea.Cmd {
	return nil
}

// Update handles messages
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Handle full view mode separately
	if m.fullViewMode {
		switch msg := msg.(type) {
		case tea.KeyMsg:
			switch msg.String() {
			case "ctrl+c":
				return m, tea.Quit
			case "q", "esc", "v":
				m.fullViewMode = false
				m.copyMessage = ""
				return m, nil
			case "c":
				// Copy content to clipboard via OSC 52
				if m.cursor < len(m.flatNodes) {
					node := m.flatNodes[m.cursor].Node
					content := getClipboardContent(node)
					osc52.New(content).WriteTo(os.Stderr)
					m.copyMessage = "✓ Copied to clipboard!"
					return m, tea.Tick(2*time.Second, func(t time.Time) tea.Msg {
						return clearCopyMsgMsg{}
					})
				}
			}
		case tea.WindowSizeMsg:
			m.width = msg.Width
			m.height = msg.Height
			m.detailViewport.Width = m.width - 4
			m.detailViewport.Height = m.height - 4
			// Re-wrap content for new terminal width to fix scroll calculation
			if m.cursor < len(m.flatNodes) {
				node := m.flatNodes[m.cursor].Node
				content := FormatFullValue(node)
				wrappedContent := wrapContent(content, m.width-6)
				m.detailViewport.SetContent(wrappedContent)
			}
		case clearCopyMsgMsg:
			m.copyMessage = ""
			return m, nil
		}
		// Pass other messages to viewport for scrolling
		var cmd tea.Cmd
		m.detailViewport, cmd = m.detailViewport.Update(msg)
		return m, cmd
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit

		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
				m.ensureVisible()
			}

		case "down", "j":
			if m.cursor < len(m.flatNodes)-1 {
				m.cursor++
				m.ensureVisible()
			}

		case "enter", " ":
			if m.cursor < len(m.flatNodes) {
				node := m.flatNodes[m.cursor].Node
				if len(node.Children) > 0 {
					node.Collapsed = !node.Collapsed
					m.updateFlatNodes()
				} else {
					// Leaf node - enter full view mode
					content := FormatFullValue(node)
					// Wrap content to viewport width for correct scroll calculation
					// viewport width (m.width-4) minus border (2) = m.width-6
					wrappedContent := wrapContent(content, m.width-6)
					m.detailViewport = viewport.New(m.width-4, m.height-4)
					m.detailViewport.SetContent(wrappedContent)
					m.fullViewMode = true
				}
			}

		case "left", "h":
			if m.cursor < len(m.flatNodes) {
				node := m.flatNodes[m.cursor].Node
				if !node.Collapsed && len(node.Children) > 0 {
					node.Collapsed = true
					m.updateFlatNodes()
				} else if node.Depth > 0 {
					// Move to parent
					m.moveToParent()
				}
			}

		case "right", "l":
			if m.cursor < len(m.flatNodes) {
				node := m.flatNodes[m.cursor].Node
				if node.Collapsed && len(node.Children) > 0 {
					node.Collapsed = false
					m.updateFlatNodes()
				}
			}

		case "e":
			// Expand all
			m.expandAll(m.root)
			m.updateFlatNodes()

		case "c":
			// Collapse all
			m.collapseAll(m.root)
			m.root.Collapsed = false // Keep root expanded
			m.flatNodes = FlattenTree(m.root)
			m.cursor = 0
			m.offset = 0
			return m, nil

		case "d":
			// Toggle detail panel
			m.showDetail = !m.showDetail

		case "v":
			// Enter full view mode for current node
			if m.cursor < len(m.flatNodes) {
				node := m.flatNodes[m.cursor].Node
				content := FormatFullValue(node)
				// Wrap content to viewport width for correct scroll calculation
				// viewport width (m.width-4) minus border (2) = m.width-6
				wrappedContent := wrapContent(content, m.width-6)
				m.detailViewport = viewport.New(m.width-4, m.height-4)
				m.detailViewport.SetContent(wrappedContent)
				m.fullViewMode = true
			}

		case "home", "g":
			m.cursor = 0
			m.offset = 0

		case "end", "G":
			m.cursor = len(m.flatNodes) - 1
			m.ensureVisible()

		case "pgup":
			m.cursor -= m.getTreeHeight() / 2
			if m.cursor < 0 {
				m.cursor = 0
			}
			m.ensureVisible()

		case "pgdown":
			m.cursor += m.getTreeHeight() / 2
			if m.cursor >= len(m.flatNodes) {
				m.cursor = len(m.flatNodes) - 1
			}
			m.ensureVisible()
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.ready = true
	}

	return m, nil
}

func (m *Model) ensureVisible() {
	treeHeight := m.getTreeHeight()
	if m.cursor < m.offset {
		m.offset = m.cursor
	} else if m.cursor >= m.offset+treeHeight {
		m.offset = m.cursor - treeHeight + 1
	}
}

func (m *Model) getTreeHeight() int {
	height := m.height - 6 // Title + help + borders
	if m.showDetail {
		height -= m.detailHeight + 2
	}
	if height < 5 {
		height = 5
	}
	return height
}

func (m *Model) moveToParent() {
	if m.cursor < len(m.flatNodes) {
		currentDepth := m.flatNodes[m.cursor].Node.Depth
		for i := m.cursor - 1; i >= 0; i-- {
			if m.flatNodes[i].Node.Depth < currentDepth {
				m.cursor = i
				m.ensureVisible()
				break
			}
		}
	}
}

func (m *Model) expandAll(node *common.TreeNode) {
	node.Collapsed = false
	for _, child := range node.Children {
		m.expandAll(child)
	}
}

func (m *Model) collapseAll(node *common.TreeNode) {
	node.Collapsed = true
	for _, child := range node.Children {
		m.collapseAll(child)
	}
}

// wrapContent wraps text content to fit within the specified width
// This ensures the viewport calculates correct line count for scrolling
func wrapContent(content string, width int) string {
	if width <= 0 {
		return content
	}
	return lipgloss.NewStyle().Width(width).Render(content)
}

// View renders the UI
func (m Model) View() string {
	if !m.ready {
		return "Loading..."
	}

	// Full view mode
	if m.fullViewMode {
		return m.renderFullView()
	}

	var b strings.Builder

	// Title
	title := titleStyle.Render(fmt.Sprintf(" 📁 %s ", m.result.Filename))
	formatInfo := infoStyle.Render(m.result.GetFormatDescription())
	b.WriteString(title + " " + formatInfo + "\n")

	// Tree view
	treeHeight := m.getTreeHeight()
	treeWidth := m.width - 4

	var treeLines []string
	endIdx := m.offset + treeHeight
	if endIdx > len(m.flatNodes) {
		endIdx = len(m.flatNodes)
	}

	for i := m.offset; i < endIdx; i++ {
		node := m.flatNodes[i].Node
		selected := i == m.cursor
		line := m.renderTreeLine(node, selected, treeWidth)
		treeLines = append(treeLines, line)
	}

	// Pad with empty lines
	for len(treeLines) < treeHeight {
		treeLines = append(treeLines, strings.Repeat(" ", treeWidth))
	}

	treeContent := strings.Join(treeLines, "\n")
	treeBox := borderStyle.Width(treeWidth).Render(treeContent)
	b.WriteString(treeBox + "\n")

	// Detail panel
	if m.showDetail && m.cursor < len(m.flatNodes) {
		detailLines := FormatValuePreview(m.flatNodes[m.cursor].Node, m.detailHeight)
		detailContent := strings.Join(detailLines, "\n")
		detailBox := detailBorderStyle.Width(treeWidth).Height(m.detailHeight).Render(detailContent)
		b.WriteString(detailBox + "\n")
	}

	// Help
	help := helpStyle.Render("↑↓/jk: navigate • ←→/hl: collapse/expand • Enter: toggle • e: expand all • c: collapse all • d: toggle detail • v: full view • q: quit")
	b.WriteString(help)

	// Status
	status := infoStyle.Render(fmt.Sprintf(" %d/%d ", m.cursor+1, len(m.flatNodes)))
	b.WriteString(status)

	return b.String()
}

func (m Model) renderFullView() string {
	var b strings.Builder

	// Title bar
	node := m.flatNodes[m.cursor].Node
	title := titleStyle.Render(fmt.Sprintf(" 🔍 Full View: %s ", node.Key))
	b.WriteString(title)

	// Show copy message if present
	if m.copyMessage != "" {
		copyMsgStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("114")).
			Bold(true)
		b.WriteString(" " + copyMsgStyle.Render(m.copyMessage))
	}
	b.WriteString("\n")

	// Viewport with content
	// Height must match viewport.Height (m.height-4) for correct scroll calculation
	viewportStyle := detailBorderStyle.Width(m.width - 4).Height(m.height - 4)
	b.WriteString(viewportStyle.Render(m.detailViewport.View()) + "\n")

	// Help
	scrollInfo := fmt.Sprintf(" %d%% ", int(m.detailViewport.ScrollPercent()*100))
	help := helpStyle.Render("↑↓/jk: scroll • PgUp/PgDn: page • c: copy • q/esc/v: back to tree")
	b.WriteString(help + infoStyle.Render(scrollInfo))

	return b.String()
}

func (m Model) renderTreeLine(node *common.TreeNode, selected bool, width int) string {
	indent := strings.Repeat("  ", node.Depth)
	prefix := ""
	valueStr := ""

	// Determine prefix
	if len(node.Children) > 0 {
		if node.Collapsed {
			prefix = "▶ "
		} else {
			prefix = "▼ "
		}
	} else {
		prefix = "  "
	}

	// Add type icon (Nerd Font or standard)
	typeIcon := ""
	if m.nerdFont {
		typeIcon = getNerdFontIcon(node.Type) + " "
	}

	// Format key with type-specific styling
	var keyStyle lipgloss.Style
	switch node.Type {
	case "object":
		keyStyle = typeObjectStyle
	case "array":
		keyStyle = typeArrayStyle
	case "string":
		keyStyle = typeStringStyle
	case "number":
		keyStyle = typeNumberStyle
	case "bool":
		keyStyle = typeBoolStyle
	default:
		keyStyle = normalStyle
	}

	// Format value
	switch node.Type {
	case "object":
		if node.Collapsed {
			valueStr = fmt.Sprintf("{...} (%d)", len(node.Children))
		} else if len(node.Children) > 0 {
			valueStr = "{"
		} else {
			valueStr = "{}"
		}
	case "array":
		if node.Collapsed {
			valueStr = fmt.Sprintf("[...] (%d)", len(node.Children))
		} else if len(node.Children) > 0 {
			valueStr = "["
		} else {
			valueStr = "[]"
		}
	case "string":
		s := fmt.Sprintf("%v", node.Value)
		if len(s) > 40 {
			s = s[:37] + "..."
		}
		s = strings.ReplaceAll(s, "\n", "\\n")
		s = strings.ReplaceAll(s, "\r", "\\r")
		valueStr = fmt.Sprintf(`"%s"`, s)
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

	keyStr := keyStyle.Render(typeIcon + node.Key)
	line := fmt.Sprintf("%s%s%s: %s", indent, prefix, keyStr, valueStr)

	// Truncate if needed
	visibleLen := len(indent) + len(prefix) + len(node.Key) + 2 + len(valueStr)
	if visibleLen > width-4 {
		maxVal := width - len(indent) - len(prefix) - len(node.Key) - 7
		if maxVal > 3 {
			if len(valueStr) > maxVal {
				valueStr = valueStr[:maxVal-3] + "..."
			}
		}
		line = fmt.Sprintf("%s%s%s: %s", indent, prefix, keyStr, valueStr)
	}

	if selected {
		return selectedStyle.Render("→ " + line)
	}
	return "  " + line
}

// Run starts the TUI application
func Run(result *parser.ParseResult, nerdFont bool) error {
	model := NewModel(result, nerdFont)
	p := tea.NewProgram(model, tea.WithAltScreen())
	_, err := p.Run()
	return err
}
