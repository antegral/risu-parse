// Package pngcard provides parsing for PNG character cards
package pngcard

import "github.com/antegral/risu-parser/pkg/charx"

// PNGCard represents a parsed PNG character card
type PNGCard struct {
	*charx.CharacterCard

	// PNG-specific
	EmbeddedAssets map[string][]byte `json:"-"` // chara-ext-asset_:N -> binary
	IsEncrypted    bool              `json:"-"` // RCC encrypted
	PasswordNeeded bool              `json:"-"` // User password required
}

// RCCMetadata represents RCC encryption metadata
type RCCMetadata struct {
	UsePassword bool `json:"usePassword"`
}

// TextChunk represents a PNG tEXt chunk
type TextChunk struct {
	Keyword string
	Value   string
}
