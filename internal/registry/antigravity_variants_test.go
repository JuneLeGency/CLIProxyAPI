package registry

import "testing"

func TestAntigravityVariantsPreserveRemoteDefinitionsAndCloneCapabilities(t *testing.T) {
	base := &ModelInfo{ID: "gemini-3.8-flash-high", ContextLength: 1048576,
		Thinking:                 &ThinkingSupport{Min: 1, Max: 65535},
		SupportedInputModalities: []string{"text", "image", "audio"}}
	explicit := &ModelInfo{ID: "gemini-3.8-flash-medium", ContextLength: 123456}
	models := withAntigravityVariants([]*ModelInfo{base, explicit}, nil)
	byID := make(map[string]*ModelInfo)
	for _, model := range models {
		if byID[model.ID] != nil {
			t.Fatalf("duplicate ID %s", model.ID)
		}
		byID[model.ID] = model
	}
	if byID[explicit.ID] != explicit || explicit.ContextLength != 123456 {
		t.Fatal("explicit remote metadata was overwritten")
	}
	low := byID["gemini-3.8-flash-low"]
	if low == nil || low.ContextLength != base.ContextLength || low.OwnedBy != "antigravity" {
		t.Fatal("missing family variant metadata")
	}
	low.Thinking.Min = 99
	low.SupportedInputModalities[0] = "changed"
	if base.Thinking.Min != 1 || base.SupportedInputModalities[0] != "text" {
		t.Fatal("variant mutation leaked into shared catalog")
	}
	if byID["chat_23310"] != nil || byID["tab_flash_lite_preview"] != nil {
		t.Fatal("opaque editor routes became chat models")
	}
}

func TestAntigravityVariantsSurviveIndependentCatalogReads(t *testing.T) {
	first := GetAntigravityModels()
	for _, model := range first {
		if model.ID == "gemini-3.8-flash-low" {
			model.DisplayName = "changed"
		}
	}
	found := false
	for _, model := range GetAntigravityModels() {
		if model.ID == "gemini-3.8-flash-low" {
			found = true
			if model.DisplayName == "changed" {
				t.Fatal("caller mutated subsequent catalog reads")
			}
		}
	}
	if !found {
		t.Fatal("variant missing from refreshed catalog view")
	}
}

func TestAntigravityLegacyGeminiMetadataSurvivesRemoteRetirement(t *testing.T) {
	for _, model := range withAntigravityVariants(nil, nil) {
		if model.ID == "gemini-2.5-pro" {
			if model.ContextLength != 1048576 || model.Thinking == nil || model.Thinking.Min != 128 {
				t.Fatal("legacy Gemini metadata is missing or borrowed from a newer Pro model")
			}
			return
		}
	}
	t.Fatal("account-visible legacy Pro model disappeared with the remote Gemini catalog")
}
