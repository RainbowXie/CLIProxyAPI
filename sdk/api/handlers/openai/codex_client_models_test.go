package openai

import (
	"encoding/json"
	"sync"
	"os"
	"path/filepath"
	"testing"
)

func TestSetCodexCatalogFileMergesExternalModels(t *testing.T) {
	// Create a temporary catalog file with a custom model.
	dir := t.TempDir()
	catalogPath := filepath.Join(dir, "custom_catalog.json")

	catalog := codexClientModelsPayload{
		Models: []map[string]any{
			{
				"slug":         "mimo-v2.5-pro[1m]",
				"display_name": "MiMo V2.5 Pro",
				"description":  "MiMo V2.5 Pro with 1M context",
				"context_window": 1000000,
				"max_context_window": 1000000,
			},
		},
	}
	data, err := json.Marshal(catalog)
	if err != nil {
		t.Fatalf("marshal catalog: %v", err)
	}
	if err := os.WriteFile(catalogPath, data, 0644); err != nil {
		t.Fatalf("write catalog: %v", err)
	}

	// Set the catalog file path.
	SetCodexCatalogFile(catalogPath)

	// Reset the sync.Once so the templates are reloaded.
	codexClientModelTemplatesOnce = sync.Once{}
	codexClientModelTemplates = nil
	codexClientDefaultTemplate = nil
	codexClientModelTemplatesErr = nil

	templates, _, err := loadCodexClientModelTemplates()
	if err != nil {
		t.Fatalf("loadCodexClientModelTemplates: %v", err)
	}

	mimo, ok := templates["mimo-v2.5-pro[1m]"]
	if !ok {
		t.Fatal("expected mimo-v2.5-pro[1m] in templates after loading external catalog")
	}

	got, _ := mimo["context_window"].(float64)
	if got != 1000000 {
		t.Fatalf("mimo context_window = %v, want 1000000", got)
	}

	gotMax, _ := mimo["max_context_window"].(float64)
	if gotMax != 1000000 {
		t.Fatalf("mimo max_context_window = %v, want 1000000", gotMax)
	}
}
