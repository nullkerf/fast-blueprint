package recipe

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// ManifestName is the file each generated project carries, recording the
// exact recipe used to generate it. `fast-blueprint delivery add` reads it
// instead of re-asking identity questions.
const ManifestName = "fast-blueprint.json"

// Manifest is the on-disk record of a generation run.
type Manifest struct {
	FastBlueprintVersion string `json:"fast_blueprint_version"`
	Recipe               Recipe `json:"recipe"`
}

// WriteManifest marshals the manifest into dir/fast-blueprint.json.
func WriteManifest(dir, version string, r Recipe) error {
	m := Manifest{FastBlueprintVersion: version, Recipe: r}
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, ManifestName), append(data, '\n'), 0o644)
}

// ReadManifest loads dir/fast-blueprint.json.
func ReadManifest(dir string) (Manifest, error) {
	var m Manifest
	data, err := os.ReadFile(filepath.Join(dir, ManifestName))
	if err != nil {
		return m, fmt.Errorf("no %s found in %s — is this a fast-blueprint project? (%w)", ManifestName, dir, err)
	}
	if err := json.Unmarshal(data, &m); err != nil {
		return m, fmt.Errorf("corrupt %s: %w", ManifestName, err)
	}
	return m, nil
}
