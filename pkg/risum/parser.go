package risum

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/antegral/risu-parser/pkg/common"
)

const (
	MagicNumber = 111 // 0x6F
	Version     = 0

	AssetMarker = 1
	EndMarker   = 0
)

var (
	ErrInvalidMagic   = errors.New("invalid magic number: expected 111 (0x6F)")
	ErrInvalidVersion = errors.New("unsupported version: expected 0")
	ErrInvalidType    = errors.New("invalid module type: expected 'risuModule'")
	ErrDataTooShort   = errors.New("data too short to parse")
	ErrUnknownMarker  = errors.New("unknown marker in asset section")
)

// Parse parses a .risum file and returns a RisuModule
func Parse(data []byte) (*RisuModule, error) {
	if len(data) < 6 {
		return nil, ErrDataTooShort
	}

	pos := 0

	// Step 1: Verify magic number
	magic := data[pos]
	pos++
	if magic != MagicNumber {
		return nil, fmt.Errorf("%w: got %d", ErrInvalidMagic, magic)
	}

	// Step 2: Verify version
	version := data[pos]
	pos++
	if version != Version {
		return nil, fmt.Errorf("%w: got %d", ErrInvalidVersion, version)
	}

	// Step 3: Read main data length (Little-Endian uint32)
	mainLen := common.ReadU32LE(data, pos)
	pos += 4

	if pos+int(mainLen) > len(data) {
		return nil, ErrDataTooShort
	}

	// Step 4: Read and decode main data (RPack encoded JSON)
	mainEncoded := data[pos : pos+int(mainLen)]
	pos += int(mainLen)

	mainDecoded := common.RPackDecode(mainEncoded)

	// Step 5: Parse JSON
	var risumFile RisumFile
	if err := json.Unmarshal(mainDecoded, &risumFile); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	if risumFile.Type != "risuModule" {
		return nil, fmt.Errorf("%w: got '%s'", ErrInvalidType, risumFile.Type)
	}

	if risumFile.Module == nil {
		return nil, errors.New("module data is nil")
	}

	module := risumFile.Module

	// Step 6: Parse assets
	rawAssets := make([][]byte, 0)
	for pos < len(data) {
		marker := data[pos]
		pos++

		if marker == EndMarker {
			break
		} else if marker == AssetMarker {
			if pos+4 > len(data) {
				return nil, ErrDataTooShort
			}

			assetLen := common.ReadU32LE(data, pos)
			pos += 4

			if pos+int(assetLen) > len(data) {
				return nil, ErrDataTooShort
			}

			assetEncoded := data[pos : pos+int(assetLen)]
			pos += int(assetLen)

			assetDecoded := common.RPackDecode(assetEncoded)
			rawAssets = append(rawAssets, assetDecoded)
		} else {
			return nil, fmt.Errorf("%w: %d", ErrUnknownMarker, marker)
		}
	}

	module.RawAssets = rawAssets

	return module, nil
}

// ToMap converts RisuModule to a map for tree visualization
func (m *RisuModule) ToMap() map[string]interface{} {
	result := make(map[string]interface{})

	result["name"] = m.Name
	result["description"] = m.Description
	result["id"] = m.ID

	if len(m.Lorebook) > 0 {
		lorebook := make([]interface{}, len(m.Lorebook))
		for i, entry := range m.Lorebook {
			lorebook[i] = map[string]interface{}{
				"key":          entry.Key,
				"secondkey":    entry.SecondKey,
				"insertorder":  entry.InsertOrder,
				"comment":      entry.Comment,
				"content":      entry.Content,
				"mode":         entry.Mode,
				"alwaysActive": entry.AlwaysActive,
				"selective":    entry.Selective,
				"useRegex":     entry.UseRegex,
				"folder":       entry.Folder,
			}
		}
		result["lorebook"] = lorebook
	}

	if len(m.Regex) > 0 {
		regex := make([]interface{}, len(m.Regex))
		for i, script := range m.Regex {
			regex[i] = map[string]interface{}{
				"comment":  script.Comment,
				"in":       script.In,
				"out":      script.Out,
				"type":     script.Type,
				"flag":     script.Flag,
				"ableFlag": script.AbleFlag,
			}
		}
		result["regex"] = regex
	}

	if len(m.Trigger) > 0 {
		trigger := make([]interface{}, len(m.Trigger))
		for i, script := range m.Trigger {
			trigger[i] = map[string]interface{}{
				"comment":        script.Comment,
				"type":           script.Type,
				"conditions":     script.Conditions,
				"effect":         script.Effect,
				"lowLevelAccess": script.LowLevelAccess,
			}
		}
		result["trigger"] = trigger
	}

	if m.CJS != "" {
		result["cjs"] = m.CJS
	}

	if m.LowLevelAccess {
		result["lowLevelAccess"] = m.LowLevelAccess
	}

	if m.HideIcon {
		result["hideIcon"] = m.HideIcon
	}

	if m.BackgroundEmbedding != "" {
		result["backgroundEmbedding"] = m.BackgroundEmbedding
	}

	if len(m.Assets) > 0 {
		assets := make([]interface{}, len(m.Assets))
		for i, asset := range m.Assets {
			assets[i] = map[string]interface{}{
				"name":      asset[0],
				"assetId":   asset[1],
				"extension": asset[2],
			}
		}
		result["assets"] = assets
	}

	if m.Namespace != "" {
		result["namespace"] = m.Namespace
	}

	if m.CustomModuleToggle != "" {
		result["customModuleToggle"] = m.CustomModuleToggle
	}

	if m.MCP != nil {
		result["mcp"] = map[string]interface{}{
			"url": m.MCP.URL,
		}
	}

	if len(m.RawAssets) > 0 {
		result["rawAssetsCount"] = len(m.RawAssets)
	}

	return result
}
