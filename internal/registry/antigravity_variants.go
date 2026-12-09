package registry

import "encoding/json"

// Keep known legacy family metadata when the remote Gemini catalog retires an
// ID that Antigravity accounts still expose. Never synthesize entitlement.
var antigravityFallbackGeminiModels = func() map[string]*ModelInfo {
	var embedded staticModelsJSON
	if errDecode := json.Unmarshal(embeddedModelsJSON, &embedded); errDecode != nil {
		return nil
	}
	byID := make(map[string]*ModelInfo, len(embedded.Gemini))
	for _, model := range embedded.Gemini {
		if model != nil {
			byID[model.ID] = model
		}
	}
	return byID
}()

// These named account-catalog variants were observed on 2026-10-10. The
// service still intersects this metadata with each account's fetched model
// IDs, so adding a definition never grants an account access to a model.
// Family metadata is a fallback; an explicit remote definition takes priority.
// Enrich on read so remote catalog refreshes cannot erase local variants or
// disable updates for unrelated providers.
var antigravityVariants = []struct {
	id, base, display string
	geminiBase        bool
}{
	{"gemini-2.5-flash", "gemini-3.5-flash-lite", "Gemini 3.5 Flash Lite (2.5 Flash route)", false},
	{"gemini-2.5-flash-lite", "gemini-3.5-flash-lite", "Gemini 3.5 Flash Lite (2.5 Flash Lite route)", false},
	{"gemini-2.5-flash-thinking", "gemini-3.5-flash-lite", "Gemini 3.5 Flash Lite (2.5 Flash Thinking route)", false},
	{"gemini-2.5-pro", "gemini-2.5-pro", "Gemini 2.5 Pro", true},
	{"gemini-3-flash-agent", "gemini-3.5-flash", "Gemini 3.5 Flash (High)", true},
	{"gemini-3.1-pro-high", "gemini-pro-agent", "Gemini 3.1 Pro (High)", false},
	{"gemini-3.5-flash-extra-low", "gemini-3.5-flash", "Gemini 3.5 Flash (Low)", true},
	{"gemini-3.5-flash-low", "gemini-3.5-flash", "Gemini 3.5 Flash (Medium)", true},
	{"gemini-3.6-flash-low", "gemini-3.6-flash-high", "Gemini 3.6 Flash (Low)", false},
	{"gemini-3.6-flash-medium", "gemini-3.6-flash-high", "Gemini 3.6 Flash (Medium)", false},
	{"gemini-3.6-flash-tiered", "gemini-3.6-flash-high", "Gemini 3.6 Flash (Tiered)", false},
	{"gemini-3.7-flash-low", "gemini-3.7-flash-high", "Gemini 3.7 Flash (Low)", false},
	{"gemini-3.7-flash-medium", "gemini-3.7-flash-high", "Gemini 3.7 Flash (Medium)", false},
	{"gemini-3.7-flash-tiered", "gemini-3.7-flash-high", "Gemini 3.7 Flash (Tiered)", false},
	{"gemini-3.8-flash-low", "gemini-3.8-flash-high", "Gemini 3.8 Flash (Low)", false},
	{"gemini-3.8-flash-medium", "gemini-3.8-flash-high", "Gemini 3.8 Flash (Medium)", false},
	{"gemini-3.8-flash-tiered", "gemini-3.8-flash-high", "Gemini 3.8 Flash (Tiered)", false},
}

func withAntigravityVariants(models, gemini []*ModelInfo) []*ModelInfo {
	byID := make(map[string]*ModelInfo, len(models))
	for _, model := range models {
		if model != nil {
			byID[model.ID] = model
		}
	}
	geminiByID := make(map[string]*ModelInfo, len(gemini))
	for _, model := range gemini {
		if model != nil {
			geminiByID[model.ID] = model
		}
	}
	for _, variant := range antigravityVariants {
		if byID[variant.id] != nil {
			continue
		}
		base := byID[variant.base]
		if variant.geminiBase {
			base = geminiByID[variant.base]
			if base == nil {
				base = antigravityFallbackGeminiModels[variant.base]
			}
		}
		if base == nil {
			continue
		}
		model := cloneModelInfo(base)
		model.ID, model.Name = variant.id, variant.id
		model.MetadataModelID = ""
		model.Type, model.OwnedBy = "antigravity", "antigravity"
		model.DisplayName, model.Description = variant.display, variant.display
		if model.ContextLength == 0 {
			model.ContextLength = model.InputTokenLimit
		}
		if model.MaxCompletionTokens == 0 {
			model.MaxCompletionTokens = model.OutputTokenLimit
		}
		models = append(models, model)
		byID[variant.id] = model
	}
	return models
}
