// Package risum provides parsing for .risum (RisuModule) files
package risum

// RisuModule represents a parsed .risum file
type RisuModule struct {
	Name                 string              `json:"name"`
	Description          string              `json:"description"`
	ID                   string              `json:"id"`
	Lorebook             []LoreBookEntry     `json:"lorebook,omitempty"`
	Regex                []CustomScript      `json:"regex,omitempty"`
	Trigger              []TriggerScript     `json:"trigger,omitempty"`
	CJS                  string              `json:"cjs,omitempty"`
	LowLevelAccess       bool                `json:"lowLevelAccess,omitempty"`
	HideIcon             bool                `json:"hideIcon,omitempty"`
	BackgroundEmbedding  string              `json:"backgroundEmbedding,omitempty"`
	Assets               [][3]string         `json:"assets,omitempty"` // [name, assetId, extension]
	Namespace            string              `json:"namespace,omitempty"`
	CustomModuleToggle   string              `json:"customModuleToggle,omitempty"`
	MCP                  *MCPConfig          `json:"mcp,omitempty"`
	RawAssets            [][]byte            `json:"-"` // Decoded asset binaries
}

// MCPConfig represents MCP server configuration
type MCPConfig struct {
	URL string `json:"url"`
}

// LoreBookEntry represents a lorebook entry
type LoreBookEntry struct {
	Key          string `json:"key"`           // Comma-separated trigger keywords
	SecondKey    string `json:"secondkey"`     // Secondary key for selective mode
	InsertOrder  int    `json:"insertorder"`   // Insertion order (lower = earlier)
	Comment      string `json:"comment"`       // Display name
	Content      string `json:"content"`       // Lorebook content (supports @@directives)
	Mode         string `json:"mode"`          // multiple, constant, normal, child, folder
	AlwaysActive bool   `json:"alwaysActive"`  // Always active flag
	Selective    bool   `json:"selective"`     // Selective mode
	UseRegex     bool   `json:"useRegex,omitempty"`
	Folder       string `json:"folder,omitempty"`
}

// CustomScript represents a regex script
type CustomScript struct {
	Comment  string `json:"comment"`           // Script name/description
	In       string `json:"in"`                // Input regex pattern
	Out      string `json:"out"`               // Output replacement string
	Type     string `json:"type"`              // Script type (editoutput, editinput, etc.)
	Flag     string `json:"flag,omitempty"`    // Regex flags (g, i, m, etc.)
	AbleFlag bool   `json:"ableFlag,omitempty"`
}

// TriggerScript represents a trigger script
type TriggerScript struct {
	Comment        string             `json:"comment"`                  // Script name/description
	Type           string             `json:"type"`                     // start, manual, output, input, display, request
	Conditions     []TriggerCondition `json:"conditions"`               // Condition array
	Effect         []TriggerEffect    `json:"effect"`                   // Effect array
	LowLevelAccess bool               `json:"lowLevelAccess,omitempty"`
}

// TriggerCondition represents a trigger condition
type TriggerCondition struct {
	Type  string      `json:"type"`
	Value interface{} `json:"value"`
}

// TriggerEffect represents a trigger effect
type TriggerEffect struct {
	Type  string      `json:"type"`
	Value interface{} `json:"value"`
}

// RisumFile represents the top-level .risum file structure
type RisumFile struct {
	Type   string      `json:"type"`   // Should be "risuModule"
	Module *RisuModule `json:"module"`
}
