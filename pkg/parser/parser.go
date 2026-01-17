// Package parser provides unified parsing for all RisuAI file formats
package parser

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/antegral/risu-parser/pkg/charx"
	"github.com/antegral/risu-parser/pkg/common"
	"github.com/antegral/risu-parser/pkg/pngcard"
	"github.com/antegral/risu-parser/pkg/preset"
	"github.com/antegral/risu-parser/pkg/risum"
)

// ParseResult represents the unified result of parsing any RisuAI file
type ParseResult struct {
	Format   common.RisuFileFormat
	Filename string

	// Parsed data (one will be non-nil based on format)
	Module  *risum.RisuModule
	Preset  *preset.BotPreset
	Card    *charx.CharacterCard
	PNGCard *pngcard.PNGCard

	// Raw data for tree visualization
	RawData map[string]any

	// Errors encountered during parsing
	Errors []error
}

var (
	ErrUnknownFormat = errors.New("unknown or unsupported file format")
	ErrReadFailed    = errors.New("failed to read file")
)

// ParseFile parses a file by path with auto-detection
func ParseFile(path string, password string) (*ParseResult, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrReadFailed, err)
	}

	return Parse(data, filepath.Base(path), password)
}

// Parse parses data with auto-detection based on filename and content
func Parse(data []byte, filename string, password string) (*ParseResult, error) {
	format := common.DetectRisuFormat(data, filename)

	result := &ParseResult{
		Format:   format,
		Filename: filename,
		Errors:   make([]error, 0),
	}

	switch format {
	case common.FormatRisum:
		module, err := risum.Parse(data)
		if err != nil {
			result.Errors = append(result.Errors, err)
			return result, err
		}
		result.Module = module
		result.RawData = module.ToMap()

	case common.FormatRisuPreset:
		p, err := preset.Parse(data)
		if err != nil {
			result.Errors = append(result.Errors, err)
			return result, err
		}
		result.Preset = p
		result.RawData = p.ToMap()

	case common.FormatRisup:
		p, err := preset.ParseRisup(data)
		if err != nil {
			result.Errors = append(result.Errors, err)
			return result, err
		}
		result.Preset = p
		result.RawData = p.ToMap()

	case common.FormatCharX, common.FormatCharXJpeg:
		card, err := charx.Parse(data)
		if err != nil {
			result.Errors = append(result.Errors, err)
			return result, err
		}
		result.Card = card
		result.RawData = card.ToMap()

	case common.FormatPNGCard:
		card, err := pngcard.Parse(data, password)
		if err != nil {
			result.Errors = append(result.Errors, err)
			return result, err
		}
		result.PNGCard = card
		result.Card = card.CharacterCard
		result.RawData = card.ToMap()

	case common.FormatJSONCard, common.FormatJSONPreset, common.FormatJSONLorebook, common.FormatJSONRegex:
		return parseJSON(data, filename, result)

	default:
		// Try to detect by content
		return tryParseByContent(data, filename, password, result)
	}

	return result, nil
}

func parseJSON(data []byte, filename string, result *ParseResult) (*ParseResult, error) {
	var rawData map[string]any
	if err := json.Unmarshal(data, &rawData); err != nil {
		result.Errors = append(result.Errors, err)
		return result, err
	}

	result.RawData = rawData

	// Detect JSON type by content
	if typeVal, ok := rawData["type"].(string); ok {
		switch typeVal {
		case "risuModule":
			// This shouldn't happen (risum is binary), but handle anyway
			result.Format = common.FormatJSONCard
		case "risu", "lorebook":
			result.Format = common.FormatJSONLorebook
		case "regex":
			result.Format = common.FormatJSONRegex
		}
	}

	// Check for character card structure
	if _, hasSpec := rawData["spec"]; hasSpec {
		result.Format = common.FormatJSONCard
		card := jsonToCard(rawData)
		result.Card = card
		return result, nil
	}

	// Check for data section (CCv3)
	if dataSection, ok := rawData["data"].(map[string]any); ok {
		if _, hasName := dataSection["name"]; hasName {
			result.Format = common.FormatJSONCard
			card := jsonToCard(rawData)
			result.Card = card
			return result, nil
		}
	}

	// Check for preset structure
	if _, hasMainPrompt := rawData["mainPrompt"]; hasMainPrompt {
		result.Format = common.FormatJSONPreset
		p, err := preset.ParseJSON(data)
		if err == nil {
			result.Preset = p
		}
		return result, nil
	}

	// Check for character card without spec (flat structure)
	if _, hasFirstMes := rawData["first_mes"]; hasFirstMes {
		result.Format = common.FormatJSONCard
		card := jsonToCard(rawData)
		result.Card = card
		return result, nil
	}

	// Default to JSON card
	result.Format = common.FormatJSONCard
	return result, nil
}

func jsonToCard(data map[string]any) *charx.CharacterCard {
	card := &charx.CharacterCard{
		RawData: data,
	}

	// Check for CCv3 structure
	if dataSection, ok := data["data"].(map[string]any); ok {
		mapToCardFields(card, dataSection)
		if v, ok := data["spec"].(string); ok {
			card.Spec = v
		}
		if v, ok := data["spec_version"].(string); ok {
			card.SpecVersion = v
		}
	} else {
		mapToCardFields(card, data)
	}

	return card
}

func mapToCardFields(card *charx.CharacterCard, data map[string]any) {
	if v, ok := data["name"].(string); ok {
		card.Name = v
	}
	if v, ok := data["description"].(string); ok {
		card.Description = v
	}
	if v, ok := data["first_mes"].(string); ok {
		card.FirstMessage = v
	}
	if v, ok := data["personality"].(string); ok {
		card.Personality = v
	}
	if v, ok := data["scenario"].(string); ok {
		card.Scenario = v
	}
	if v, ok := data["mes_example"].(string); ok {
		card.MesExample = v
	}
	if v, ok := data["creator_notes"].(string); ok {
		card.CreatorNotes = v
	}
	if v, ok := data["system_prompt"].(string); ok {
		card.SystemPrompt = v
	}
	if v, ok := data["post_history_instructions"].(string); ok {
		card.PostHistoryInstructions = v
	}
	if v, ok := data["creator"].(string); ok {
		card.Creator = v
	}
	if v, ok := data["character_version"].(string); ok {
		card.CharacterVersion = v
	}

	if arr, ok := data["tags"].([]interface{}); ok {
		card.Tags = make([]string, 0, len(arr))
		for _, item := range arr {
			if s, ok := item.(string); ok {
				card.Tags = append(card.Tags, s)
			}
		}
	}
}

func tryParseByContent(data []byte, filename string, password string, result *ParseResult) (*ParseResult, error) {
	ext := strings.ToLower(filepath.Ext(filename))

	// Try risum first
	if common.IsRisum(data) {
		module, err := risum.Parse(data)
		if err == nil {
			result.Format = common.FormatRisum
			result.Module = module
			result.RawData = module.ToMap()
			return result, nil
		}
	}

	// Try ZIP (charx)
	if common.IsZIP(data) {
		card, err := charx.Parse(data)
		if err == nil {
			result.Format = common.FormatCharX
			result.Card = card
			result.RawData = card.ToMap()
			return result, nil
		}
	}

	// Try PNG
	if common.IsPNG(data) {
		card, err := pngcard.Parse(data, password)
		if err == nil {
			result.Format = common.FormatPNGCard
			result.PNGCard = card
			result.Card = card.CharacterCard
			result.RawData = card.ToMap()
			return result, nil
		}
	}

	// Try JSON
	if common.IsJSON(data) {
		return parseJSON(data, filename, result)
	}

	// Try compressed preset
	if common.IsGzip(data) || ext == ".risupreset" {
		p, err := preset.Parse(data)
		if err == nil {
			result.Format = common.FormatRisuPreset
			result.Preset = p
			result.RawData = p.ToMap()
			return result, nil
		}
	}

	result.Errors = append(result.Errors, ErrUnknownFormat)
	return result, ErrUnknownFormat
}

// ToTree converts ParseResult to a tree structure for visualization
func (r *ParseResult) ToTree() *common.TreeNode {
	rootName := fmt.Sprintf("%s (%s)", r.Filename, r.Format)

	if r.RawData != nil {
		return common.BuildTreeFromMap(r.RawData, rootName)
	}

	return common.NewTreeNode(rootName, nil, "object")
}

// GetFormatDescription returns a human-readable format description
func (r *ParseResult) GetFormatDescription() string {
	switch r.Format {
	case common.FormatRisum:
		return "RisuModule (.risum) - Module with lorebook, regex, triggers"
	case common.FormatRisuPreset:
		return "RisuPreset (.risupreset) - Bot preset with prompts and settings"
	case common.FormatRisup:
		return "RisuPreset (.risup) - Bot preset (RPack wrapped)"
	case common.FormatCharX:
		return "CharX (.charx) - Character archive (ZIP)"
	case common.FormatCharXJpeg:
		return "CharX (.jpg/.jpeg) - Character archive (ZIP disguised)"
	case common.FormatPNGCard:
		return "PNG Card (.png) - Character with embedded tEXt chunks"
	case common.FormatJSONCard:
		return "JSON Card (.json) - Character card data"
	case common.FormatJSONPreset:
		return "JSON Preset (.json) - Bot preset data"
	case common.FormatJSONLorebook:
		return "JSON Lorebook (.json) - Lorebook entries"
	case common.FormatJSONRegex:
		return "JSON Regex (.json) - Regex scripts"
	default:
		return "Unknown format"
	}
}
