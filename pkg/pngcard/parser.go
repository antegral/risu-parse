package pngcard

import (
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/antegral/risu-parser/pkg/charx"
	"github.com/antegral/risu-parser/pkg/common"
)

var PNGSignature = []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}

var (
	ErrInvalidPNG      = errors.New("invalid PNG signature")
	ErrNoCharacterData = errors.New("no character data found in PNG")
	ErrPasswordNeeded  = errors.New("password required for encrypted card")
	ErrRCCDecryption   = errors.New("RCC decryption failed")
)

// Parse parses a PNG character card
func Parse(data []byte, password string) (*PNGCard, error) {
	// Verify PNG signature
	if !common.IsPNG(data) {
		return nil, ErrInvalidPNG
	}

	// Read tEXt chunks
	chunks, err := readTextChunks(data)
	if err != nil {
		return nil, fmt.Errorf("failed to read PNG chunks: %w", err)
	}

	card := &PNGCard{
		CharacterCard:  &charx.CharacterCard{},
		EmbeddedAssets: make(map[string][]byte),
	}

	// Get character data (ccv3 preferred over chara)
	cardDataB64 := ""
	if v, ok := chunks["ccv3"]; ok {
		cardDataB64 = v
	} else if v, ok := chunks["chara"]; ok {
		cardDataB64 = v
	}

	if cardDataB64 == "" {
		return nil, ErrNoCharacterData
	}

	// Check for RCC encryption
	if strings.HasPrefix(cardDataB64, "rcc||") {
		card.IsEncrypted = true
		decrypted, needPassword, err := decryptRCC(cardDataB64, password)
		if err != nil {
			if needPassword {
				card.PasswordNeeded = true
				return nil, ErrPasswordNeeded
			}
			return nil, fmt.Errorf("%w: %v", ErrRCCDecryption, err)
		}
		cardDataB64 = decrypted
	}

	// Base64 decode
	cardJSON, err := base64.StdEncoding.DecodeString(cardDataB64)
	if err != nil {
		return nil, fmt.Errorf("failed to decode base64: %w", err)
	}

	// Parse JSON
	if err := parseCardJSON(cardJSON, card.CharacterCard); err != nil {
		return nil, fmt.Errorf("failed to parse card JSON: %w", err)
	}

	// Extract embedded assets
	for key, value := range chunks {
		if strings.HasPrefix(key, "chara-ext-asset_:") {
			index := strings.TrimPrefix(key, "chara-ext-asset_:")
			assetData, err := base64.StdEncoding.DecodeString(value)
			if err == nil {
				card.EmbeddedAssets["asset_"+index] = assetData
			}
		}
	}

	return card, nil
}

func readTextChunks(data []byte) (map[string]string, error) {
	chunks := make(map[string]string)
	pos := 8 // Skip PNG signature

	for pos < len(data) {
		if pos+8 > len(data) {
			break
		}

		// Read chunk length (Big-Endian)
		chunkLen := binary.BigEndian.Uint32(data[pos : pos+4])
		pos += 4

		// Read chunk type
		if pos+4 > len(data) {
			break
		}
		chunkType := string(data[pos : pos+4])
		pos += 4

		// Check bounds for chunk data + CRC
		if pos+int(chunkLen)+4 > len(data) {
			break
		}

		// Read chunk data
		chunkData := data[pos : pos+int(chunkLen)]
		pos += int(chunkLen)

		// Skip CRC
		pos += 4

		// Stop at IEND
		if chunkType == "IEND" {
			break
		}

		// Parse tEXt chunks
		if chunkType == "tEXt" {
			// Find null separator
			nullPos := -1
			for i, b := range chunkData {
				if b == 0 {
					nullPos = i
					break
				}
			}
			if nullPos != -1 && nullPos < len(chunkData) {
				keyword := string(chunkData[:nullPos])
				value := string(chunkData[nullPos+1:])
				chunks[keyword] = value
			}
		}
	}

	return chunks, nil
}

func decryptRCC(data string, password string) (string, bool, error) {
	parts := strings.Split(data, "||")
	if len(parts) < 5 {
		return "", false, errors.New("invalid RCC format")
	}

	version := parts[1]
	encryptedB64 := parts[2]
	// hash := parts[3] // Not used for decryption
	metadataB64 := parts[4]

	if version != "rccv1" {
		return "", false, fmt.Errorf("unsupported RCC version: %s", version)
	}

	// Parse metadata
	var metadata RCCMetadata
	metadataJSON, err := base64.StdEncoding.DecodeString(metadataB64)
	if err == nil {
		json.Unmarshal(metadataJSON, &metadata)
	}

	// Determine decryption key
	decryptKey := "RISU_NONE"
	if metadata.UsePassword {
		if password == "" {
			return "", true, errors.New("password required")
		}
		decryptKey = password
	}

	// Decrypt
	encryptedData, err := base64.StdEncoding.DecodeString(encryptedB64)
	if err != nil {
		return "", false, fmt.Errorf("failed to decode encrypted data: %w", err)
	}

	decrypted, err := common.DecryptAESGCM(encryptedData, decryptKey)
	if err != nil {
		return "", false, fmt.Errorf("decryption failed: %w", err)
	}

	// Return as base64
	return base64.StdEncoding.EncodeToString(decrypted), false, nil
}

func parseCardJSON(data []byte, card *charx.CharacterCard) error {
	var rawData map[string]any
	if err := json.Unmarshal(data, &rawData); err != nil {
		return err
	}

	card.RawData = rawData

	// Check if data is nested (CCv3 format)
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

func mapToCard(card *charx.CharacterCard, data map[string]any) {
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
}

// ToMap converts PNGCard to a map for tree visualization
func (c *PNGCard) ToMap() map[string]interface{} {
	result := c.CharacterCard.ToMap()

	if len(c.EmbeddedAssets) > 0 {
		assetList := make([]string, 0, len(c.EmbeddedAssets))
		for name := range c.EmbeddedAssets {
			assetList = append(assetList, name)
		}
		result["_embedded_png_assets"] = assetList
	}

	result["_is_encrypted"] = c.IsEncrypted

	return result
}
