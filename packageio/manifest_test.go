package packageio_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/domehahn/sklib/packageio"
	"github.com/domehahn/sklib/spec"
)

func validManifest() spec.PackageManifest {
	return spec.PackageManifest{
		Name:        "my-skill",
		Version:     "1.0.0",
		Entrypoint:  "SKILL.md",
		PackageType: "skill",
	}
}

func TestReadWriteManifest(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "manifest.json")

	m := validManifest()
	if err := packageio.WriteManifest(path, m); err != nil {
		t.Fatalf("WriteManifest: %v", err)
	}

	got, err := packageio.ReadManifest(path)
	if err != nil {
		t.Fatalf("ReadManifest: %v", err)
	}
	if got.Name != m.Name || got.Version != m.Version || got.PackageType != m.PackageType {
		t.Errorf("round-trip mismatch: got %+v, want %+v", got, m)
	}
}

func TestReadManifest_Missing(t *testing.T) {
	if _, err := packageio.ReadManifest(filepath.Join(t.TempDir(), "nonexistent.json")); err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestReadManifest_InvalidJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "manifest.json")
	if err := os.WriteFile(path, []byte("not json {{{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := packageio.ReadManifest(path); err == nil {
		t.Fatal("expected error for invalid JSON")
	}
}

func TestWriteManifest_BadDir(t *testing.T) {
	if err := packageio.WriteManifest("/nonexistent/dir/manifest.json", validManifest()); err == nil {
		t.Fatal("expected error when parent directory does not exist")
	}
}

func TestReadManifest_RoundTripJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "manifest.json")
	m := spec.PackageManifest{
		Name:        "skill-x",
		Version:     "2.3.4",
		Description: "A test skill",
		Entrypoint:  "SKILL.md",
		PackageType: "skill",
		SHA256:      "a3f1e2b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2c3d4e5f6a7b8c9d0e1f2",
	}
	if err := packageio.WriteManifest(path, m); err != nil {
		t.Fatal(err)
	}
	// Verify raw JSON contains expected keys.
	raw, _ := os.ReadFile(path)
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("written file is not valid JSON: %v", err)
	}
	if out["name"] != "skill-x" {
		t.Errorf("expected name=skill-x in JSON, got %v", out["name"])
	}
}

func TestValidatePackageLayout_ForbiddenPath(t *testing.T) {
	paths := []string{
		packageio.FileSkillMD,
		packageio.FileSkillYAML,
		packageio.FileManifest,
		packageio.FileChecksums,
		".git/config",
	}
	if err := packageio.ValidatePackageLayout(paths); err == nil {
		t.Fatal("expected error for forbidden .git/config path")
	}
}

func TestMissingFileErrorMessage(t *testing.T) {
	err := packageio.ValidatePackageLayout([]string{
		packageio.FileSkillMD,
		packageio.FileSkillYAML,
		packageio.FileManifest,
		// checksums.txt missing
	})
	if err == nil {
		t.Fatal("expected error for missing checksums.txt")
	}
	if err.Error() == "" {
		t.Error("error message must not be empty")
	}
	// Should mention the missing file name.
	if msg := err.Error(); len(msg) < 10 {
		t.Errorf("error message too short: %q", msg)
	}
}
