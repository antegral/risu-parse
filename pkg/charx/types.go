// Package charx provides parsing for .charx, .jpg, .jpeg files (ZIP archives)
package charx

import (
	"github.com/antegral/risu-parser/pkg/risum"
)

// CharacterCard represents a parsed character card
type CharacterCard struct {
	// Basic info
	Name                    string   `json:"name"`
	Description             string   `json:"description"`
	FirstMessage            string   `json:"first_mes"`
	Personality             string   `json:"personality,omitempty"`
	Scenario                string   `json:"scenario,omitempty"`
	MesExample              string   `json:"mes_example,omitempty"`
	CreatorNotes            string   `json:"creator_notes,omitempty"`
	SystemPrompt            string   `json:"system_prompt,omitempty"`
	PostHistoryInstructions string   `json:"post_history_instructions,omitempty"`

	// Metadata
	Tags             []string `json:"tags,omitempty"`
	Creator          string   `json:"creator,omitempty"`
	CharacterVersion string   `json:"character_version,omitempty"`

	// CCv3 specific
	Spec        string            `json:"spec,omitempty"`         // "chara_card_v3"
	SpecVersion string            `json:"spec_version,omitempty"` // "3.0"
	Assets      []CharacterAsset  `json:"assets,omitempty"`
	Extensions  map[string]any    `json:"extensions,omitempty"`

	// Additional data
	AlternateGreetings    []string `json:"alternate_greetings,omitempty"`
	GroupOnlyGreetings    []string `json:"group_only_greetings,omitempty"`

	// Embedded content
	Module     *risum.RisuModule  `json:"-"`
	FileAssets map[string][]byte  `json:"-"` // path -> binary

	// Raw data for full access
	RawData map[string]any `json:"-"`
}

// CharacterAsset represents an asset reference in CCv3
type CharacterAsset struct {
	Type string `json:"type"` // icon, emotion, background, user_icon, other
	URI  string `json:"uri"`  // Relative path
	Name string `json:"name,omitempty"`
	Ext  string `json:"ext,omitempty"`
}

// CCv3Card represents the full CCv3 card structure
type CCv3Card struct {
	Spec        string         `json:"spec"`
	SpecVersion string         `json:"spec_version"`
	Data        *CCv3CardData  `json:"data"`
}

// CCv3CardData represents the data section of CCv3
type CCv3CardData struct {
	Name                    string           `json:"name"`
	Description             string           `json:"description"`
	Personality             string           `json:"personality,omitempty"`
	Scenario                string           `json:"scenario,omitempty"`
	FirstMes                string           `json:"first_mes"`
	MesExample              string           `json:"mes_example,omitempty"`
	CreatorNotes            string           `json:"creator_notes,omitempty"`
	SystemPrompt            string           `json:"system_prompt,omitempty"`
	PostHistoryInstructions string           `json:"post_history_instructions,omitempty"`
	Tags                    []string         `json:"tags,omitempty"`
	Creator                 string           `json:"creator,omitempty"`
	CharacterVersion        string           `json:"character_version,omitempty"`
	Assets                  []CharacterAsset `json:"assets,omitempty"`
	Extensions              map[string]any   `json:"extensions,omitempty"`
	AlternateGreetings      []string         `json:"alternate_greetings,omitempty"`
	GroupOnlyGreetings      []string         `json:"group_only_greetings,omitempty"`
}
