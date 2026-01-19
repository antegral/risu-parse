// Package preset provides parsing for .risupreset and .risup files
package preset

// BotPreset represents a parsed bot preset
type BotPreset struct {
	Name               string              `json:"name,omitempty"`
	APIType            string              `json:"apiType,omitempty"`
	AIModel            string              `json:"aiModel,omitempty"`
	SubModel           string              `json:"subModel,omitempty"`
	MainPrompt         string              `json:"mainPrompt"`
	Jailbreak          string              `json:"jailbreak"`
	GlobalNote         string              `json:"globalNote"`
	Temperature        int                 `json:"temperature"`
	MaxContext         int                 `json:"maxContext"`
	MaxResponse        int                 `json:"maxResponse"`
	FrequencyPenalty   int                 `json:"frequencyPenalty"`
	PresencePenalty    int                 `json:"PresensePenalty"` // Note: typo is intentional (matches RisuAI)
	FormatingOrder     []string            `json:"formatingOrder,omitempty"`
	PromptTemplate     []PromptItem        `json:"promptTemplate,omitempty"`
	Bias               [][2]interface{}    `json:"bias,omitempty"` // [string, number]
	Ooba               *OobaSettings       `json:"ooba,omitempty"`
	AINConfig          *AINSettings        `json:"ainconfig,omitempty"`
	NAISettings        *NAISettings        `json:"NAISettings,omitempty"`
	TopP               float64             `json:"top_p,omitempty"`
	TopK               int                 `json:"top_k,omitempty"`
	MinP               float64             `json:"min_p,omitempty"`
	RepetitionPenalty  float64             `json:"repetition_penalty,omitempty"`
	RawData            map[string]any      `json:"-"` // Original parsed data
}

// PromptItem represents a prompt template item
type PromptItem struct {
	Type        string `json:"type"`
	Type2       string `json:"type2,omitempty"`
	Text        string `json:"text,omitempty"`
	Role        string `json:"role,omitempty"` // user, assistant, system
	InnerFormat string `json:"innerFormat,omitempty"`
}

// OobaSettings represents Oobabooga settings
type OobaSettings struct {
	// Various Ooba-specific settings
	FormatingOrder []string `json:"formatingOrder,omitempty"`
}

// AINSettings represents AIN settings
type AINSettings struct {
	// Various AIN-specific settings
}

// NAISettings represents NovelAI settings
type NAISettings struct {
	// Various NovelAI-specific settings
}

// PresetWrapper represents the outer wrapper of encrypted preset
type PresetWrapper struct {
	Type          string `msgpack:"type" json:"type"`                   // Should be "preset"
	PresetVersion int    `msgpack:"presetVersion" json:"presetVersion"` // 0 or 2
	Preset        []byte `msgpack:"preset,omitempty" json:"preset,omitempty"` // Version 0
	Pres          []byte `msgpack:"pres,omitempty" json:"pres,omitempty"`     // Version 2
}
