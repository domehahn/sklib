package specio_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/domehahn/sklib/spec"
	"github.com/domehahn/sklib/specio"
)

func TestReadWriteSkillYAML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "skill.yaml")

	s := spec.Skill{
		Name:        "my-skill",
		Version:     "1.0.0",
		Description: "Does something useful.",
		Entrypoint:  "SKILL.md",
		CompatibleWith: []spec.Platform{spec.PlatformCodex},
	}

	if err := specio.WriteSkillYAML(path, s); err != nil {
		t.Fatalf("WriteSkillYAML: %v", err)
	}

	got, err := specio.ReadSkillYAML(path)
	if err != nil {
		t.Fatalf("ReadSkillYAML: %v", err)
	}
	if got.Name != s.Name || got.Version != s.Version || got.Description != s.Description {
		t.Errorf("round-trip mismatch: got %+v, want %+v", got, s)
	}
}

func TestReadSkillYAML_Missing(t *testing.T) {
	if _, err := specio.ReadSkillYAML(filepath.Join(t.TempDir(), "nonexistent.yaml")); err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestReadWriteAgentSkillsManifest(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "agent-skills.yaml")

	m := spec.AgentSkillsManifest{
		Version: 1,
		Skills: []spec.ManifestSkill{
			{Name: "my-skill", Version: "1.0.0"},
		},
	}

	if err := specio.WriteAgentSkillsManifest(path, m); err != nil {
		t.Fatalf("WriteAgentSkillsManifest: %v", err)
	}

	got, err := specio.ReadAgentSkillsManifest(path)
	if err != nil {
		t.Fatalf("ReadAgentSkillsManifest: %v", err)
	}
	if len(got.Skills) != 1 || got.Skills[0].Name != "my-skill" {
		t.Errorf("round-trip mismatch: %+v", got)
	}
}

func TestReadAgentSkillsManifest_Missing(t *testing.T) {
	if _, err := specio.ReadAgentSkillsManifest(filepath.Join(t.TempDir(), "nonexistent.yaml")); err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestReadWriteAgentSkillsLock(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "agent-skills.lock.yaml")

	l := spec.AgentSkillsLock{
		Version: 1,
		Skills: []spec.LockedSkill{
			{
				Name:    "my-skill",
				Version: "1.0.0",
				Source:  "skillforge://my-skill@1.0.0",
				SHA256:  "a3f1e2b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2c3d4e5f6a7b8c9d0e1f2",
			},
		},
	}

	if err := specio.WriteAgentSkillsLock(path, l); err != nil {
		t.Fatalf("WriteAgentSkillsLock: %v", err)
	}

	got, err := specio.ReadAgentSkillsLock(path)
	if err != nil {
		t.Fatalf("ReadAgentSkillsLock: %v", err)
	}
	if len(got.Skills) != 1 || got.Skills[0].Name != "my-skill" || got.Skills[0].SHA256 != l.Skills[0].SHA256 {
		t.Errorf("round-trip mismatch: %+v", got)
	}
}

func TestReadAgentSkillsLock_Missing(t *testing.T) {
	if _, err := specio.ReadAgentSkillsLock(filepath.Join(t.TempDir(), "nonexistent.yaml")); err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestReadWritePackageManifest(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "manifest.json")

	m := spec.PackageManifest{
		Name:        "my-skill",
		Version:     "1.0.0",
		Entrypoint:  "SKILL.md",
		PackageType: "skill",
	}

	if err := specio.WritePackageManifest(path, m); err != nil {
		t.Fatalf("WritePackageManifest: %v", err)
	}

	got, err := specio.ReadPackageManifest(path)
	if err != nil {
		t.Fatalf("ReadPackageManifest: %v", err)
	}
	if got.Name != m.Name || got.Version != m.Version || got.PackageType != m.PackageType {
		t.Errorf("round-trip mismatch: got %+v, want %+v", got, m)
	}
}

func TestReadPackageManifest_Missing(t *testing.T) {
	if _, err := specio.ReadPackageManifest(filepath.Join(t.TempDir(), "nonexistent.json")); err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestWriteSkillYAML_BadDir(t *testing.T) {
	s := spec.Skill{Name: "my-skill", Version: "1.0.0"}
	if err := specio.WriteSkillYAML("/nonexistent/dir/skill.yaml", s); err == nil {
		t.Fatal("expected error when parent directory does not exist")
	}
}

func TestWriteAgentSkillsManifest_BadDir(t *testing.T) {
	m := spec.AgentSkillsManifest{Version: 1}
	if err := specio.WriteAgentSkillsManifest("/nonexistent/dir/agent-skills.yaml", m); err == nil {
		t.Fatal("expected error when parent directory does not exist")
	}
}

func TestWriteAgentSkillsLock_BadDir(t *testing.T) {
	l := spec.AgentSkillsLock{Version: 1}
	if err := specio.WriteAgentSkillsLock("/nonexistent/dir/lock.yaml", l); err == nil {
		t.Fatal("expected error when parent directory does not exist")
	}
}

func TestWritePackageManifest_BadDir(t *testing.T) {
	m := spec.PackageManifest{Name: "x", Version: "1.0.0"}
	if err := specio.WritePackageManifest("/nonexistent/dir/manifest.json", m); err == nil {
		t.Fatal("expected error when parent directory does not exist")
	}
}

func TestReadWriteAgentSkillsLock_TreeDigestRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "agent-skills.lock.yaml")
	const td = "sha256:0dc5d8a2fb332ca98a49a9d5ec09d1bf0c87a6e85a9c9ebac74e35ffdb6f45c8"
	in := spec.AgentSkillsLock{Version: spec.LockVersion2, Skills: []spec.LockedSkill{{
		Name: "my-skill", Version: "1.0.0", Source: "reg",
		SHA256: "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855", TreeDigest: td,
	}}}
	if err := specio.WriteAgentSkillsLock(path, in); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "tree_digest: "+td) {
		t.Errorf("tree_digest not serialised as the skillspec field name:\n%s", raw)
	}
	out, err := specio.ReadAgentSkillsLock(path)
	if err != nil {
		t.Fatal(err)
	}
	if out.Version != 2 || len(out.Skills) != 1 || out.Skills[0].TreeDigest != td {
		t.Fatalf("round trip lost tree_digest: %+v", out)
	}
	if err := spec.ValidateLockBasic(*out); err != nil {
		t.Fatalf("round-tripped lock invalid: %v", err)
	}
}

func TestWriteAgentSkillsLock_OmitsEmptyTreeDigest(t *testing.T) {
	path := filepath.Join(t.TempDir(), "agent-skills.lock.yaml")
	in := spec.AgentSkillsLock{Version: spec.LockVersion1, Skills: []spec.LockedSkill{{
		Name: "my-skill", Version: "1.0.0", Source: "reg", SHA256: "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
	}}}
	if err := specio.WriteAgentSkillsLock(path, in); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(path)
	if strings.Contains(string(raw), "tree_digest") {
		t.Errorf("a version 1 entry without a tree digest must not write the field:\n%s", raw)
	}
}
