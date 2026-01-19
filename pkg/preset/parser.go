package preset

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"

	"github.com/antegral/risu-parser/pkg/common"
	"github.com/vmihailenco/msgpack/v5"
)

const (
	EncryptionKey = "risupreset"
)

// extBytes is a wrapper for handling msgpack extension types as raw bytes
type extBytes struct {
	data []byte
}

func (e *extBytes) MarshalMsgpack() ([]byte, error) {
	return e.data, nil
}

func (e *extBytes) UnmarshalMsgpack(b []byte) error {
	e.data = make([]byte, len(b))
	copy(e.data, b)
	return nil
}

func init() {
	// Register extension type handlers for common JS msgpack extension types
	// Extension type 0 is commonly used by msgpackr/msgpack-lite for Buffer/Uint8Array
	msgpack.RegisterExtDecoder(0, extBytes{}, func(d *msgpack.Decoder, v reflect.Value, extLen int) error {
		b := make([]byte, extLen)
		_, err := d.Buffered().Read(b)
		if err != nil {
			return err
		}
		v.Set(reflect.ValueOf(extBytes{data: b}))
		return nil
	})
}

var (
	ErrInvalidType      = errors.New("invalid type: expected 'preset'")
	ErrNoPresetData     = errors.New("no preset data found")
	ErrDecryptionFailed = errors.New("failed to decrypt preset")
)

// Parse parses a .risupreset file
func Parse(data []byte) (*BotPreset, error) {
	return parsePreset(data, false)
}

// ParseRisup parses a .risup file (RPack wrapped)
func ParseRisup(data []byte) (*BotPreset, error) {
	return parsePreset(data, true)
}

func parsePreset(data []byte, isRisup bool) (*BotPreset, error) {
	// Step 1: RPack decode if .risup
	if isRisup {
		data = common.RPackDecode(data)
	}

	// Step 2: Decompress (gzip/deflate/zlib)
	decompressed, err := common.Decompress(data)
	if err != nil {
		return nil, fmt.Errorf("failed to decompress: %w", err)
	}

	// Step 3: MessagePack decode wrapper
	var wrapper PresetWrapper
	if err := msgpack.Unmarshal(decompressed, &wrapper); err != nil {
		return nil, fmt.Errorf("failed to decode wrapper: %w", err)
	}

	if wrapper.Type != "preset" {
		return nil, fmt.Errorf("%w: got '%s'", ErrInvalidType, wrapper.Type)
	}

	// Step 4: Get encrypted preset data
	var encryptedPreset []byte
	if wrapper.Preset != nil {
		encryptedPreset = wrapper.Preset
	} else if wrapper.Pres != nil {
		encryptedPreset = wrapper.Pres
	} else {
		return nil, ErrNoPresetData
	}

	// Step 5: AES-GCM decrypt
	decrypted, err := common.DecryptAESGCM(encryptedPreset, EncryptionKey)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrDecryptionFailed, err)
	}

	// Step 6: MessagePack decode preset (with extension type handling)
	var rawData map[string]any
	dec := msgpack.NewDecoder(bytes.NewReader(decrypted))
	dec.SetCustomStructTag("json")
	// Handle unknown extension types by returning raw bytes
	dec.SetMapDecoder(func(d *msgpack.Decoder) (interface{}, error) {
		return d.DecodeMap()
	})
	if err := dec.Decode(&rawData); err != nil {
		return nil, fmt.Errorf("failed to decode preset: %w", err)
	}

	// Convert to BotPreset struct
	preset := mapToPreset(rawData)
	preset.RawData = rawData

	return preset, nil
}

// ParseJSON parses a JSON preset file (unencrypted)
func ParseJSON(data []byte) (*BotPreset, error) {
	var rawData map[string]any
	if err := json.Unmarshal(data, &rawData); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	preset := mapToPreset(rawData)
	preset.RawData = rawData

	return preset, nil
}

func mapToPreset(data map[string]any) *BotPreset {
	preset := &BotPreset{
		Temperature:      80,  // Default
		MaxContext:       4000,
		MaxResponse:      300,
		FrequencyPenalty: 70,
		PresencePenalty:  70,
	}

	if v, ok := data["name"].(string); ok {
		preset.Name = v
	}
	if v, ok := data["apiType"].(string); ok {
		preset.APIType = v
	}
	if v, ok := data["aiModel"].(string); ok {
		preset.AIModel = v
	}
	if v, ok := data["subModel"].(string); ok {
		preset.SubModel = v
	}
	if v, ok := data["mainPrompt"].(string); ok {
		preset.MainPrompt = v
	}
	if v, ok := data["jailbreak"].(string); ok {
		preset.Jailbreak = v
	}
	if v, ok := data["globalNote"].(string); ok {
		preset.GlobalNote = v
	}

	// Handle numeric values (can be int or float from msgpack)
	if v := getNumber(data, "temperature"); v != nil {
		preset.Temperature = int(*v)
	}
	if v := getNumber(data, "maxContext"); v != nil {
		preset.MaxContext = int(*v)
	}
	if v := getNumber(data, "maxResponse"); v != nil {
		preset.MaxResponse = int(*v)
	}
	if v := getNumber(data, "frequencyPenalty"); v != nil {
		preset.FrequencyPenalty = int(*v)
	}
	if v := getNumber(data, "PresensePenalty"); v != nil {
		preset.PresencePenalty = int(*v)
	}

	if v := getNumber(data, "top_p"); v != nil {
		preset.TopP = *v
	}
	if v := getNumber(data, "top_k"); v != nil {
		preset.TopK = int(*v)
	}
	if v := getNumber(data, "min_p"); v != nil {
		preset.MinP = *v
	}
	if v := getNumber(data, "repetition_penalty"); v != nil {
		preset.RepetitionPenalty = *v
	}

	// Handle formatingOrder
	if arr, ok := data["formatingOrder"].([]interface{}); ok {
		preset.FormatingOrder = make([]string, 0, len(arr))
		for _, item := range arr {
			if s, ok := item.(string); ok {
				preset.FormatingOrder = append(preset.FormatingOrder, s)
			}
		}
	}

	// Handle promptTemplate
	if arr, ok := data["promptTemplate"].([]interface{}); ok {
		preset.PromptTemplate = make([]PromptItem, 0, len(arr))
		for _, item := range arr {
			if m, ok := item.(map[string]interface{}); ok {
				pi := PromptItem{}
				if v, ok := m["type"].(string); ok {
					pi.Type = v
				}
				if v, ok := m["type2"].(string); ok {
					pi.Type2 = v
				}
				if v, ok := m["text"].(string); ok {
					pi.Text = v
				}
				if v, ok := m["role"].(string); ok {
					pi.Role = v
				}
				if v, ok := m["innerFormat"].(string); ok {
					pi.InnerFormat = v
				}
				preset.PromptTemplate = append(preset.PromptTemplate, pi)
			}
		}
	}

	return preset
}

func getNumber(data map[string]any, key string) *float64 {
	v, ok := data[key]
	if !ok {
		return nil
	}

	switch n := v.(type) {
	case float64:
		return &n
	case float32:
		f := float64(n)
		return &f
	case int:
		f := float64(n)
		return &f
	case int64:
		f := float64(n)
		return &f
	case int32:
		f := float64(n)
		return &f
	case uint:
		f := float64(n)
		return &f
	case uint64:
		f := float64(n)
		return &f
	case uint32:
		f := float64(n)
		return &f
	case int8:
		f := float64(n)
		return &f
	case uint8:
		f := float64(n)
		return &f
	}
	return nil
}

// ToMap converts BotPreset to a map for tree visualization
func (p *BotPreset) ToMap() map[string]interface{} {
	if p.RawData != nil {
		return p.RawData
	}

	result := make(map[string]interface{})

	if p.Name != "" {
		result["name"] = p.Name
	}
	if p.APIType != "" {
		result["apiType"] = p.APIType
	}
	if p.AIModel != "" {
		result["aiModel"] = p.AIModel
	}
	if p.MainPrompt != "" {
		result["mainPrompt"] = p.MainPrompt
	}
	if p.Jailbreak != "" {
		result["jailbreak"] = p.Jailbreak
	}
	if p.GlobalNote != "" {
		result["globalNote"] = p.GlobalNote
	}

	result["temperature"] = p.Temperature
	result["maxContext"] = p.MaxContext
	result["maxResponse"] = p.MaxResponse
	result["frequencyPenalty"] = p.FrequencyPenalty
	result["PresensePenalty"] = p.PresencePenalty

	if len(p.FormatingOrder) > 0 {
		result["formatingOrder"] = p.FormatingOrder
	}

	if len(p.PromptTemplate) > 0 {
		templates := make([]interface{}, len(p.PromptTemplate))
		for i, t := range p.PromptTemplate {
			templates[i] = map[string]interface{}{
				"type":        t.Type,
				"type2":       t.Type2,
				"text":        t.Text,
				"role":        t.Role,
				"innerFormat": t.InnerFormat,
			}
		}
		result["promptTemplate"] = templates
	}

	return result
}
