package charx

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/antegral/risu-parser/pkg/common"
	"github.com/antegral/risu-parser/pkg/risum"
)

var (
	ErrNotZipFile      = errors.New("not a valid ZIP file")
	ErrNoCardJSON      = errors.New("no card.json found in archive")
	ErrInvalidCardJSON = errors.New("invalid card.json format")
)

// Parse parses a CharX archive (.charx, .jpg, .jpeg)
// Supports both pure ZIP archives and hybrid JPEG+ZIP formats
func Parse(data []byte) (*CharacterCard, error) {
	var zipData []byte

	// Check if it's a direct ZIP file
	if common.IsZIP(data) {
		zipData = data
	} else {
		// Check for hybrid JPEG+ZIP format
		zipOffset := common.FindZIPOffset(data)
		if zipOffset < 0 {
			return nil, ErrNotZipFile
		}
		zipData = data[zipOffset:]
	}

	// Open ZIP archive
	reader, err := zip.NewReader(bytes.NewReader(zipData), int64(len(zipData)))
	if err != nil {
		return nil, fmt.Errorf("failed to open ZIP: %w", err)
	}

	card := &CharacterCard{
		FileAssets: make(map[string][]byte),
	}

	var cardJSONFound bool
	var moduleData []byte

	// Read all files from archive
	for _, file := range reader.File {
		rc, err := file.Open()
		if err != nil {
			continue
		}

		content, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			continue
		}

		switch {
		case file.Name == "card.json":
			cardJSONFound = true
			if err := parseCardJSON(content, card); err != nil {
				return nil, fmt.Errorf("%w: %v", ErrInvalidCardJSON, err)
			}

		case file.Name == "module.risum":
			moduleData = content

		case strings.HasPrefix(file.Name, "assets/") && !strings.HasSuffix(file.Name, "/"):
			card.FileAssets[file.Name] = content
		}
	}

	if !cardJSONFound {
		return nil, ErrNoCardJSON
	}

	// Parse module if present
	if moduleData != nil {
		module, err := risum.Parse(moduleData)
		if err == nil {
			card.Module = module
		}
		// Silently ignore module parsing errors
	}

	return card, nil
}

func parseCardJSON(data []byte, card *CharacterCard) error {
	// First try parsing as CCv3
	var ccv3 CCv3Card
	if err := json.Unmarshal(data, &ccv3); err == nil && ccv3.Data != nil {
		card.Spec = ccv3.Spec
		card.SpecVersion = ccv3.SpecVersion
		copyFromCCv3Data(card, ccv3.Data)

		// Store raw data
		var rawData map[string]any
		json.Unmarshal(data, &rawData)
		card.RawData = rawData

		return nil
	}

	// Try parsing as flat structure
	var rawData map[string]any
	if err := json.Unmarshal(data, &rawData); err != nil {
		return err
	}

	card.RawData = rawData

	// Check if data is nested
	if dataSection, ok := rawData["data"].(map[string]any); ok {
		mapToCard(card, dataSection)
		if spec, ok := rawData["spec"].(string); ok {
			card.Spec = spec
		}
		if ver, ok := rawData["spec_version"].(string); ok {
			card.SpecVersion = ver
		}
	} else {
		mapToCard(card, rawData)
	}

	return nil
}

func copyFromCCv3Data(card *CharacterCard, data *CCv3CardData) {
	card.Name = data.Name
	card.Description = data.Description
	card.FirstMessage = data.FirstMes
	card.Personality = data.Personality
	card.Scenario = data.Scenario
	card.MesExample = data.MesExample
	card.CreatorNotes = data.CreatorNotes
	card.SystemPrompt = data.SystemPrompt
	card.PostHistoryInstructions = data.PostHistoryInstructions
	card.Tags = data.Tags
	card.Creator = data.Creator
	card.CharacterVersion = data.CharacterVersion
	card.Assets = data.Assets
	card.Extensions = data.Extensions
	card.AlternateGreetings = data.AlternateGreetings
	card.GroupOnlyGreetings = data.GroupOnlyGreetings
}

func mapToCard(card *CharacterCard, data map[string]any) {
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

	// Handle tags
	if arr, ok := data["tags"].([]interface{}); ok {
		card.Tags = make([]string, 0, len(arr))
		for _, item := range arr {
			if s, ok := item.(string); ok {
				card.Tags = append(card.Tags, s)
			}
		}
	}

	// Handle alternate_greetings
	if arr, ok := data["alternate_greetings"].([]interface{}); ok {
		card.AlternateGreetings = make([]string, 0, len(arr))
		for _, item := range arr {
			if s, ok := item.(string); ok {
				card.AlternateGreetings = append(card.AlternateGreetings, s)
			}
		}
	}

	// Handle extensions
	if ext, ok := data["extensions"].(map[string]interface{}); ok {
		card.Extensions = ext
	}

	// Handle assets
	if arr, ok := data["assets"].([]interface{}); ok {
		card.Assets = make([]CharacterAsset, 0, len(arr))
		for _, item := range arr {
			if m, ok := item.(map[string]interface{}); ok {
				asset := CharacterAsset{}
				if v, ok := m["type"].(string); ok {
					asset.Type = v
				}
				if v, ok := m["uri"].(string); ok {
					asset.URI = v
				}
				if v, ok := m["name"].(string); ok {
					asset.Name = v
				}
				if v, ok := m["ext"].(string); ok {
					asset.Ext = v
				}
				card.Assets = append(card.Assets, asset)
			}
		}
	}
}

// ToMap converts CharacterCard to a map for tree visualization
func (c *CharacterCard) ToMap() map[string]interface{} {
	if c.RawData != nil {
		result := make(map[string]interface{})
		for k, v := range c.RawData {
			result[k] = v
		}

		// Add non-JSON fields
		if c.Module != nil {
			result["_embedded_module"] = c.Module.ToMap()
		}
		if len(c.FileAssets) > 0 {
			assetList := make([]string, 0, len(c.FileAssets))
			for path := range c.FileAssets {
				assetList = append(assetList, path)
			}
			result["_file_assets"] = assetList
		}

		return result
	}

	result := make(map[string]interface{})

	if c.Spec != "" {
		result["spec"] = c.Spec
	}
	if c.SpecVersion != "" {
		result["spec_version"] = c.SpecVersion
	}

	data := make(map[string]interface{})
	data["name"] = c.Name
	data["description"] = c.Description
	data["first_mes"] = c.FirstMessage

	if c.Personality != "" {
		data["personality"] = c.Personality
	}
	if c.Scenario != "" {
		data["scenario"] = c.Scenario
	}
	if c.MesExample != "" {
		data["mes_example"] = c.MesExample
	}
	if c.CreatorNotes != "" {
		data["creator_notes"] = c.CreatorNotes
	}
	if c.SystemPrompt != "" {
		data["system_prompt"] = c.SystemPrompt
	}
	if c.PostHistoryInstructions != "" {
		data["post_history_instructions"] = c.PostHistoryInstructions
	}
	if c.Creator != "" {
		data["creator"] = c.Creator
	}
	if c.CharacterVersion != "" {
		data["character_version"] = c.CharacterVersion
	}
	if len(c.Tags) > 0 {
		data["tags"] = c.Tags
	}
	if len(c.AlternateGreetings) > 0 {
		data["alternate_greetings"] = c.AlternateGreetings
	}
	if len(c.Assets) > 0 {
		assets := make([]interface{}, len(c.Assets))
		for i, a := range c.Assets {
			assets[i] = map[string]interface{}{
				"type": a.Type,
				"uri":  a.URI,
				"name": a.Name,
				"ext":  a.Ext,
			}
		}
		data["assets"] = assets
	}
	if c.Extensions != nil {
		data["extensions"] = c.Extensions
	}

	result["data"] = data

	if c.Module != nil {
		result["_embedded_module"] = c.Module.ToMap()
	}
	if len(c.FileAssets) > 0 {
		assetList := make([]string, 0, len(c.FileAssets))
		for path := range c.FileAssets {
			assetList = append(assetList, path)
		}
		result["_file_assets"] = assetList
	}

	return result
}
