package agent

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// cachedProviderModels is one provider's last successful model list. It holds
// only model metadata (no keys) and is written 0600 in the config directory.
type cachedProviderModels struct {
	Models  []Model `json:"models"`
	Updated int64   `json:"updated,omitempty"`
}

func modelCacheKey(p Provider, cred Credential) string {
	base := p.BaseURL
	if cred.BaseURL != "" {
		base = cred.BaseURL
	}
	return p.ID + "\n" + base
}

func modelCachePath(configDir string) string { return filepath.Join(configDir, "models.json") }

func loadModelCache(configDir string) map[string]cachedProviderModels {
	if configDir == "" {
		return nil
	}
	b, err := os.ReadFile(modelCachePath(configDir))
	if err != nil {
		return nil
	}
	var cache map[string]cachedProviderModels
	if json.Unmarshal(b, &cache) != nil {
		return nil
	}
	return cache
}

func saveModelCache(configDir string, cache map[string]cachedProviderModels) {
	if configDir == "" || len(cache) == 0 {
		return
	}
	b, err := json.MarshalIndent(cache, "", "  ")
	if err != nil {
		return
	}
	if err := os.MkdirAll(configDir, 0o700); err != nil {
		return
	}
	tmp := modelCachePath(configDir) + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return
	}
	_ = os.Rename(tmp, modelCachePath(configDir))
}
