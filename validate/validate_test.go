package validate_test

import (
	"strings"
	"testing"

	"github.com/domehahn/sklib/spec"
	"github.com/domehahn/sklib/validate"
)

// ─── Result tests ────────────────────────────────────────────────────────────

func TestResult_Finalize(t *testing.T) {
	var r validate.Result
	r.AddError("field", "something broke")
	r.Finalize()
	if r.Valid {
		t.Error("Result with errors should not be valid after Finalize")
	}
}

func TestResult_FinalizeNoErrors(t *testing.T) {
	var r validate.Result
	r.AddWarning("field", "just a warning")
	r.Finalize()
	if !r.Valid {
		t.Error("Result with only warnings should be valid after Finalize")
	}
}

func TestResult_HasErrors(t *testing.T) {
	var r validate.Result
	if r.HasErrors() {
		t.Error("empty result should have no errors")
	}
	r.AddWarning("", "w")
	if r.HasErrors() {
		t.Error("result with only warning should have no errors")
	}
	r.AddError("", "e")
	if !r.HasErrors() {
		t.Error("result with error should have errors")
	}
}

func TestFindingSeverity(t *testing.T) {
	var r validate.Result
	r.AddError("f1", "err msg")
	r.AddWarning("f2", "warn msg")
	r.AddInfo("f3", "info msg")
	if len(r.Findings) != 3 {
		t.Fatalf("expected 3 findings, got %d", len(r.Findings))
	}
	if r.Findings[0].Severity != validate.SeverityError {
		t.Errorf("expected error severity, got %q", r.Findings[0].Severity)
	}
	if r.Findings[1].Severity != validate.SeverityWarning {
		t.Errorf("expected warning severity, got %q", r.Findings[1].Severity)
	}
	if r.Findings[2].Severity != validate.SeverityInfo {
		t.Errorf("expected info severity, got %q", r.Findings[2].Severity)
	}
}

// ─── Skill metadata tests ─────────────────────────────────────────────────────

func TestValidateSkillMetadata_Valid(t *testing.T) {
	s := spec.Skill{
		Name:           "my-skill",
		Version:        "1.0.0",
		Description:    "Does things.",
		CompatibleWith: []spec.Platform{spec.PlatformCodex},
		Entrypoint:     "SKILL.md",
	}
	r := validate.ValidateSkillMetadata(s, validate.Options{Strict: true})
	if !r.Valid {
		t.Errorf("expected valid, got findings: %+v", r.Findings)
	}
}

func TestValidateSkillMetadata_StrictEmptyDescription(t *testing.T) {
	s := spec.Skill{
		Name:           "my-skill",
		Version:        "1.0.0",
		CompatibleWith: []spec.Platform{spec.PlatformCodex},
	}
	r := validate.ValidateSkillMetadata(s, validate.Options{Strict: true})
	if r.Valid {
		t.Error("expected invalid (missing description in strict mode)")
	}
}

func TestValidateSkillMetadata_PermissiveEmptyDescription(t *testing.T) {
	s := spec.Skill{Name: "my-skill", Version: "1.0.0"}
	r := validate.ValidateSkillMetadata(s, validate.Options{Strict: false})
	// should produce warnings, not errors
	if !r.Valid {
		t.Errorf("expected valid in permissive mode, findings: %+v", r.Findings)
	}
	var hasWarn bool
	for _, f := range r.Findings {
		if f.Severity == validate.SeverityWarning {
			hasWarn = true
		}
	}
	if !hasWarn {
		t.Error("expected at least one warning for missing description")
	}
}

// ─── Filesystem tests ─────────────────────────────────────────────────────────

func TestValidateNoAbsoluteLocalPaths(t *testing.T) {
	r := validate.ValidateNoAbsoluteLocalPaths([]string{"/etc/passwd", "../secret"})
	if r.Valid {
		t.Error("expected invalid for absolute/traversal paths")
	}
	if !r.HasErrors() {
		t.Error("expected errors for forbidden paths")
	}
}

func TestValidateNoAbsoluteLocalPaths_Valid(t *testing.T) {
	r := validate.ValidateNoAbsoluteLocalPaths([]string{"SKILL.md", "src/main.go"})
	if !r.Valid {
		t.Errorf("expected valid, findings: %+v", r.Findings)
	}
}

func TestValidateNoObviousSecrets(t *testing.T) {
	r := validate.ValidateNoObviousSecrets([]string{"config/.env", "certs/server.pem"})
	if len(r.Findings) == 0 {
		t.Error("expected findings for obvious secret paths")
	}
	// Should be warnings, not errors
	for _, f := range r.Findings {
		if f.Severity == validate.SeverityError {
			t.Errorf("expected warning, got error: %s", f.Message)
		}
	}
}

func TestValidateNoForbiddenFiles_AbsolutePath(t *testing.T) {
	r := validate.ValidateNoForbiddenFiles([]string{"/absolute/path"})
	if len(r.Findings) == 0 {
		t.Error("expected findings for absolute path")
	}
}

// ─── AddErrorCode ─────────────────────────────────────────────────────────────

func TestAddErrorCode(t *testing.T) {
	var r validate.Result
	r.AddErrorCode("platforms", "unknown_platform", "unknown platform foo")
	if len(r.Findings) != 1 {
		t.Fatalf("expected 1 finding, got %d", len(r.Findings))
	}
	f := r.Findings[0]
	if f.Code != "unknown_platform" {
		t.Errorf("expected code %q, got %q", "unknown_platform", f.Code)
	}
	if f.Severity != validate.SeverityError {
		t.Errorf("expected error severity, got %q", f.Severity)
	}
	if f.Field != "platforms" {
		t.Errorf("expected field %q, got %q", "platforms", f.Field)
	}
}

// ─── ValidatePackageManifest ──────────────────────────────────────────────────

func validPackageManifest() spec.PackageManifest {
	return spec.PackageManifest{
		SpecVersion: 1,
		Name:        "my-skill",
		Namespace:   "default",
		Version:     "1.0.0",
		Entrypoint:  "SKILL.md",
		PackageType: "zip",
		SHA256:      validSHA,
		Files:       []string{"SKILL.md", "skill.yaml"},
	}
}

func TestValidatePackageManifest_Valid(t *testing.T) {
	r := validate.ValidatePackageManifest(validPackageManifest(), validate.Options{})
	if !r.Valid {
		t.Fatalf("expected valid, findings: %+v", r.Findings)
	}
}

func TestValidatePackageManifest_Errors(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*spec.PackageManifest)
		errStr string
	}{
		{"missing name", func(m *spec.PackageManifest) { m.Name = "" }, "name"},
		{"invalid name", func(m *spec.PackageManifest) { m.Name = "MY_SKILL" }, "name"},
		{"missing version", func(m *spec.PackageManifest) { m.Version = "" }, "version"},
		{"non-semver version", func(m *spec.PackageManifest) { m.Version = "not-a-version" }, "SemVer"},
		{"missing package_type", func(m *spec.PackageManifest) { m.PackageType = "" }, "package_type"},
		{"invalid sha256", func(m *spec.PackageManifest) { m.SHA256 = "tooshort" }, "sha256"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := validPackageManifest()
			tc.mutate(&m)
			r := validate.ValidatePackageManifest(m, validate.Options{})
			if r.Valid {
				t.Fatalf("expected invalid for %q", tc.name)
			}
			found := false
			for _, f := range r.Findings {
				if f.Field == tc.errStr || containsStr(f.Message, tc.errStr) || containsStr(f.Field, tc.errStr) {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("expected finding related to %q, got: %+v", tc.errStr, r.Findings)
			}
		})
	}
}

func TestValidatePackageManifest_ValidNamespace(t *testing.T) {
	m := validPackageManifest()
	m.Namespace = "my-org"
	r := validate.ValidatePackageManifest(m, validate.Options{})
	if !r.Valid {
		t.Fatalf("expected valid with valid namespace, findings: %+v", r.Findings)
	}
}

func TestValidatePackageManifest_InvalidNamespace(t *testing.T) {
	m := validPackageManifest()
	m.Namespace = "MY ORG"
	r := validate.ValidatePackageManifest(m, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid for bad namespace")
	}
}

// ─── ValidateManifestSkill ────────────────────────────────────────────────────

func TestValidateManifestSkill_Valid(t *testing.T) {
	s := spec.ManifestSkill{Name: "my-skill"}
	r := validate.ValidateManifestSkill(s, validate.Options{})
	if !r.Valid {
		t.Fatalf("expected valid, findings: %+v", r.Findings)
	}
}

func TestValidateManifestSkill_EmptyName(t *testing.T) {
	r := validate.ValidateManifestSkill(spec.ManifestSkill{}, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid for empty name")
	}
}

func TestValidateManifestSkill_BadName(t *testing.T) {
	r := validate.ValidateManifestSkill(spec.ManifestSkill{Name: "MY SKILL"}, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid for bad name")
	}
}

func TestValidateManifestSkill_UnknownPlatform(t *testing.T) {
	s := spec.ManifestSkill{Name: "my-skill", Platforms: []spec.Platform{"does-not-exist"}}
	r := validate.ValidateManifestSkill(s, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid for unknown platform")
	}
	found := false
	for _, f := range r.Findings {
		if f.Code == "unknown_platform" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected unknown_platform error code, got: %+v", r.Findings)
	}
}

func TestValidateManifestSkill_VersionConstraintAllowed(t *testing.T) {
	// Schema allows any string for version in a manifest skill (constraint expressions are valid).
	for _, v := range []string{"not-semver", "^1.5.0", ">=1.0 <2.0", "latest", "~2.0"} {
		s := spec.ManifestSkill{Name: "my-skill", Version: v}
		r := validate.ValidateManifestSkill(s, validate.Options{})
		if !r.Valid {
			t.Errorf("version %q should be valid (no findings), got: %+v", v, r.Findings)
		}
		for _, f := range r.Findings {
			if containsStr(f.Field, "version") {
				t.Errorf("version %q produced unexpected version finding: %+v", v, f)
			}
		}
	}
}

// ─── ValidateLockEntry ────────────────────────────────────────────────────────

const validSHA = "a3f1e2b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2c3d4e5f6a7b8c9d0e1f2"

func validLockedSkill() spec.LockedSkill {
	return spec.LockedSkill{
		Name:    "my-skill",
		Version: "1.0.0",
		Source:  "skillforge://my-skill@1.0.0",
		SHA256:  validSHA,
	}
}

func TestValidateLockEntry_Valid(t *testing.T) {
	r := validate.ValidateLockEntry(validLockedSkill(), validate.Options{})
	if !r.Valid {
		t.Fatalf("expected valid, findings: %+v", r.Findings)
	}
}

func TestValidateLockEntry_Errors(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*spec.LockedSkill)
	}{
		{"missing name", func(s *spec.LockedSkill) { s.Name = "" }},
		{"missing version", func(s *spec.LockedSkill) { s.Version = "" }},
		{"range version", func(s *spec.LockedSkill) { s.Version = "^1.0.0" }},
		{"latest version", func(s *spec.LockedSkill) { s.Version = "latest" }},
		{"missing source", func(s *spec.LockedSkill) { s.Source = "" }},
		{"bad sha256", func(s *spec.LockedSkill) { s.SHA256 = "tooshort" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := validLockedSkill()
			tc.mutate(&s)
			r := validate.ValidateLockEntry(s, validate.Options{})
			if r.Valid {
				t.Fatalf("expected invalid for %q", tc.name)
			}
		})
	}
}

// ─── ValidatePackageLayout ────────────────────────────────────────────────────

func TestValidatePackageLayout_Clean(t *testing.T) {
	r := validate.ValidatePackageLayout([]string{"SKILL.md", "skill.yaml", "README.md"})
	if !r.Valid {
		t.Fatalf("expected valid for clean paths, findings: %+v", r.Findings)
	}
	if len(r.Findings) != 0 {
		t.Errorf("expected no findings, got %+v", r.Findings)
	}
}

func TestValidatePackageLayout_BuildArtifact(t *testing.T) {
	r := validate.ValidatePackageLayout([]string{"SKILL.md", "node_modules/foo/index.js"})
	found := false
	for _, f := range r.Findings {
		if f.Severity == validate.SeverityWarning {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected warning for node_modules path")
	}
}

func TestValidatePackageLayout_ForbiddenFile(t *testing.T) {
	r := validate.ValidatePackageLayout([]string{"SKILL.md", "config/api_key.txt"})
	if r.Valid {
		t.Fatal("expected invalid for forbidden file")
	}
}

func containsStr(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 ||
		func() bool {
			for i := 0; i+len(sub) <= len(s); i++ {
				if s[i:i+len(sub)] == sub {
					return true
				}
			}
			return false
		}())
}

func TestValidateSkillFiles_Valid(t *testing.T) {
	paths := []string{
		"SKILL.md",
		"skill.yaml",
		"manifest.json",
		"checksums.txt",
	}
	r := validate.ValidateSkillFiles(paths, validate.Options{})
	if !r.Valid {
		t.Fatalf("expected valid for required file set, got findings: %+v", r.Findings)
	}
}

func TestValidateSkillFiles_MissingRequired(t *testing.T) {
	// Missing skill.yaml → layout error.
	paths := []string{"SKILL.md", "manifest.json", "checksums.txt"}
	r := validate.ValidateSkillFiles(paths, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid when required file is missing")
	}
}

func TestValidateManifestSkill_MultipleUnknownPlatforms(t *testing.T) {
	// Two unknown platforms: index 0 and index 1 → exercises itoa(0) and itoa(1).
	s := spec.ManifestSkill{
		Name:      "my-skill",
		Platforms: []spec.Platform{"does-not-exist-a", "does-not-exist-b"},
	}
	r := validate.ValidateManifestSkill(s, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid for multiple unknown platforms")
	}
	count := 0
	for _, f := range r.Findings {
		if f.Code == "unknown_platform" {
			count++
		}
	}
	if count < 2 {
		t.Errorf("expected at least 2 unknown_platform findings, got %d: %+v", count, r.Findings)
	}
}

// ─── entrypoint validation ─────────────────────────────────────────────────────

func TestValidateSkillMetadata_StrictEmptyEntrypoint(t *testing.T) {
	s := spec.Skill{
		Name:           "my-skill",
		Version:        "1.0.0",
		Description:    "desc",
		CompatibleWith: []spec.Platform{spec.PlatformCodex},
		Entrypoint:     "",
	}
	r := validate.ValidateSkillMetadata(s, validate.Options{Strict: true})
	if r.Valid {
		t.Error("expected invalid: empty entrypoint in strict mode")
	}
}

func TestValidateSkillMetadata_PermissiveEmptyEntrypointWarns(t *testing.T) {
	s := spec.Skill{Name: "my-skill", Version: "1.0.0"}
	r := validate.ValidateSkillMetadata(s, validate.Options{Strict: false})
	if !r.Valid {
		t.Fatalf("expected valid in permissive mode, findings: %+v", r.Findings)
	}
	var found bool
	for _, f := range r.Findings {
		if f.Field == "entrypoint" && f.Severity == validate.SeverityWarning {
			found = true
		}
	}
	if !found {
		t.Error("expected entrypoint warning in permissive mode")
	}
}

// ─── license validation ────────────────────────────────────────────────────────

func TestValidateSkillMetadata_LicenseControlChar(t *testing.T) {
	s := spec.Skill{Name: "my-skill", Version: "1.0.0", License: "MIT\x00"}
	r := validate.ValidateSkillMetadata(s, validate.Options{})
	if r.Valid {
		t.Error("expected invalid for license with control character")
	}
}

func TestValidateSkillMetadata_LicenseValid(t *testing.T) {
	s := spec.Skill{Name: "my-skill", Version: "1.0.0", License: "Apache-2.0"}
	r := validate.ValidateSkillMetadata(s, validate.Options{})
	var hasLicenseError bool
	for _, f := range r.Findings {
		if f.Field == "license" && f.Severity == validate.SeverityError {
			hasLicenseError = true
		}
	}
	if hasLicenseError {
		t.Error("expected no license error for valid SPDX-like string")
	}
}

// ─── source vs path mutual exclusion ──────────────────────────────────────────

func TestValidateManifestSkill_SourceAndPathBothSet(t *testing.T) {
	// Schema allows both for fallback — should be a warning, not an error.
	s := spec.ManifestSkill{Name: "my-skill", Source: "skillforge://my-skill@1.0.0", Path: "./local/my-skill"}
	r := validate.ValidateManifestSkill(s, validate.Options{})
	if !r.Valid {
		t.Fatal("expected valid (warning only) when both source and path are set")
	}
	var found bool
	for _, f := range r.Findings {
		if f.Field == "source" && f.Severity == validate.SeverityWarning {
			found = true
		}
	}
	if !found {
		t.Errorf("expected source field warning, got: %+v", r.Findings)
	}
}

func TestValidateManifestSkill_OnlySource(t *testing.T) {
	s := spec.ManifestSkill{Name: "my-skill", Source: "skillforge://my-skill@1.0.0"}
	r := validate.ValidateManifestSkill(s, validate.Options{})
	if !r.Valid {
		t.Fatalf("expected valid with only source, findings: %+v", r.Findings)
	}
}

func TestValidateManifestSkill_OnlyPath(t *testing.T) {
	s := spec.ManifestSkill{Name: "my-skill", Path: "./local/my-skill"}
	r := validate.ValidateManifestSkill(s, validate.Options{})
	if !r.Valid {
		t.Fatalf("expected valid with only path, findings: %+v", r.Findings)
	}
}

// ─── ValidateLockEntry: new fields ────────────────────────────────────────────

func TestValidateLockEntry_UnknownRegistryType(t *testing.T) {
	s := validLockedSkill()
	s.RegistryType = "s3-bucket"
	r := validate.ValidateLockEntry(s, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid for unknown registry_type")
	}
	var found bool
	for _, f := range r.Findings {
		if f.Code == "unknown_registry_type" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected unknown_registry_type code, got: %+v", r.Findings)
	}
}

func TestValidateLockEntry_KnownRegistryType(t *testing.T) {
	s := validLockedSkill()
	s.RegistryType = "skillforge"
	r := validate.ValidateLockEntry(s, validate.Options{})
	if !r.Valid {
		t.Fatalf("expected valid for known registry_type, findings: %+v", r.Findings)
	}
}

func TestValidateLockEntry_UnknownPackageType(t *testing.T) {
	s := validLockedSkill()
	s.PackageType = "rpm"
	r := validate.ValidateLockEntry(s, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid for unknown package_type")
	}
	var found bool
	for _, f := range r.Findings {
		if f.Code == "unknown_package_type" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected unknown_package_type code, got: %+v", r.Findings)
	}
}

func TestValidateLockEntry_KnownPackageTypes(t *testing.T) {
	for _, pt := range []string{"zip", "tgz"} {
		s := validLockedSkill()
		s.PackageType = pt
		r := validate.ValidateLockEntry(s, validate.Options{})
		if !r.Valid {
			t.Errorf("expected valid for package_type %q, findings: %+v", pt, r.Findings)
		}
	}
}

func TestValidateLockEntry_SourceCommitValid(t *testing.T) {
	s := validLockedSkill()
	s.SourceCommit = "a3f1e2b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0"
	r := validate.ValidateLockEntry(s, validate.Options{})
	if !r.Valid {
		t.Fatalf("expected valid for 40-char hex source_commit, findings: %+v", r.Findings)
	}
}

func TestValidateLockEntry_SourceCommitInvalid(t *testing.T) {
	cases := []string{"tooshort", "UPPERCASE000000000000000000000000000000000", "not-hex!"}
	for _, c := range cases {
		s := validLockedSkill()
		s.SourceCommit = c
		r := validate.ValidateLockEntry(s, validate.Options{})
		if r.Valid {
			t.Errorf("expected invalid source_commit for %q", c)
		}
	}
}

func TestValidateLockEntry_DownloadURLValid(t *testing.T) {
	s := validLockedSkill()
	s.DownloadURL = "https://registry.example.com/skills/my-skill-1.0.0.zip"
	r := validate.ValidateLockEntry(s, validate.Options{})
	if !r.Valid {
		t.Fatalf("expected valid for https download_url, findings: %+v", r.Findings)
	}
}

func TestValidateLockEntry_DownloadURLInvalid(t *testing.T) {
	s := validLockedSkill()
	s.DownloadURL = "ftp://old-server/skill.zip"
	r := validate.ValidateLockEntry(s, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid for ftp download_url")
	}
}

func TestValidateLockEntry_RegistryURLInvalid(t *testing.T) {
	s := validLockedSkill()
	s.RegistryURL = "not-a-url"
	r := validate.ValidateLockEntry(s, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid for non-http registry_url")
	}
}

// ─── ValidateRegistryConfig ────────────────────────────────────────────────────

func TestValidateRegistryConfig_BearerNoToken(t *testing.T) {
	reg := spec.RegistryConfig{
		Type: "skillforge",
		URL:  "https://registry.example.com",
		Auth: spec.AuthConfig{Type: "bearer"},
	}
	r := validate.ValidateRegistryConfig("my-reg", reg, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid: bearer auth without token or token_env")
	}
}

func TestValidateRegistryConfig_BearerWithTokenEnv(t *testing.T) {
	reg := spec.RegistryConfig{
		Type: "skillforge",
		URL:  "https://registry.example.com",
		Auth: spec.AuthConfig{Type: "bearer", TokenEnv: "MY_TOKEN"},
	}
	r := validate.ValidateRegistryConfig("my-reg", reg, validate.Options{})
	if !r.Valid {
		t.Fatalf("expected valid: bearer auth with token_env, findings: %+v", r.Findings)
	}
}

func TestValidateRegistryConfig_BasicMissingCredentials(t *testing.T) {
	reg := spec.RegistryConfig{
		Type: "skillforge",
		URL:  "https://registry.example.com",
		Auth: spec.AuthConfig{Type: "basic", UsernameEnv: "USER"},
	}
	r := validate.ValidateRegistryConfig("my-reg", reg, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid: basic auth without password")
	}
}

func TestValidateRegistryConfig_BasicComplete(t *testing.T) {
	reg := spec.RegistryConfig{
		Type: "skillforge",
		URL:  "https://registry.example.com",
		Auth: spec.AuthConfig{Type: "basic", UsernameEnv: "USER", PasswordEnv: "PASS"},
	}
	r := validate.ValidateRegistryConfig("my-reg", reg, validate.Options{})
	if !r.Valid {
		t.Fatalf("expected valid: basic auth with username_env + password_env, findings: %+v", r.Findings)
	}
}

func TestValidateRegistryConfig_HeaderMissingName(t *testing.T) {
	reg := spec.RegistryConfig{
		Type: "skillforge",
		URL:  "https://registry.example.com",
		Auth: spec.AuthConfig{Type: "header", TokenEnv: "MY_TOKEN"},
	}
	r := validate.ValidateRegistryConfig("my-reg", reg, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid: header auth without header_name")
	}
}

func TestValidateRegistryConfig_UnknownAuthType(t *testing.T) {
	reg := spec.RegistryConfig{
		Type: "skillforge",
		URL:  "https://registry.example.com",
		Auth: spec.AuthConfig{Type: "magic"},
	}
	r := validate.ValidateRegistryConfig("my-reg", reg, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid for unknown auth type")
	}
	var found bool
	for _, f := range r.Findings {
		if f.Code == "unknown_auth_type" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected unknown_auth_type code, got: %+v", r.Findings)
	}
}

func TestValidateRegistryConfig_NoneAuth(t *testing.T) {
	reg := spec.RegistryConfig{
		Type: "skillforge",
		URL:  "https://registry.example.com",
		Auth: spec.AuthConfig{Type: "none"},
	}
	r := validate.ValidateRegistryConfig("my-reg", reg, validate.Options{})
	if !r.Valid {
		t.Fatalf("expected valid for auth type 'none', findings: %+v", r.Findings)
	}
}

func TestValidateRegistryConfig_LocalSkipsURLCheck(t *testing.T) {
	reg := spec.RegistryConfig{
		Type: "local",
		Path: "/home/user/skills",
	}
	r := validate.ValidateRegistryConfig("local-reg", reg, validate.Options{})
	if !r.Valid {
		t.Fatalf("expected valid: local registry with path, findings: %+v", r.Findings)
	}
}

func TestValidateRegistryConfig_NonLocalBadURL(t *testing.T) {
	reg := spec.RegistryConfig{
		Type: "skillforge",
		URL:  "ftp://old.registry.example.com",
	}
	r := validate.ValidateRegistryConfig("my-reg", reg, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid: non-local registry with ftp URL")
	}
}

func TestValidateRegistryConfig_UnknownRegistryType(t *testing.T) {
	reg := spec.RegistryConfig{
		Type: "s3-bucket",
		URL:  "https://bucket.example.com",
	}
	r := validate.ValidateRegistryConfig("my-reg", reg, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid for unknown registry type in ValidateRegistryConfig")
	}
}

func TestValidateRegistryConfig_LocalRequiresPath(t *testing.T) {
	reg := spec.RegistryConfig{Type: "local"}
	r := validate.ValidateRegistryConfig("local-reg", reg, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid for local registry without path")
	}
}

func TestValidateRegistryConfig_LocalWithPath(t *testing.T) {
	reg := spec.RegistryConfig{Type: "local", Path: "/opt/skills"}
	r := validate.ValidateRegistryConfig("local-reg", reg, validate.Options{})
	if !r.Valid {
		t.Fatalf("expected valid for local registry with path, findings: %+v", r.Findings)
	}
}

// ─── compatible_with uniqueItems in ValidateSkillMetadata ─────────────────────

func TestValidateSkillMetadata_DuplicatePlatform(t *testing.T) {
	s := spec.Skill{
		Name:           "my-skill",
		Version:        "1.0.0",
		Entrypoint:     "SKILL.md",
		CompatibleWith: []spec.Platform{spec.PlatformCodex, spec.PlatformCodex},
	}
	r := validate.ValidateSkillMetadata(s, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid for duplicate platform in compatible_with")
	}
	var found bool
	for _, f := range r.Findings {
		if f.Code == "duplicate_platform" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected duplicate_platform code, got: %+v", r.Findings)
	}
}

// ─── owners validation ─────────────────────────────────────────────────────────

func TestValidateSkillMetadata_EmptyOwner(t *testing.T) {
	s := spec.Skill{Name: "my-skill", Version: "1.0.0", Owners: []string{"alice", ""}}
	r := validate.ValidateSkillMetadata(s, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid for empty owner in owners list")
	}
}

func TestValidateSkillMetadata_DuplicateOwner(t *testing.T) {
	s := spec.Skill{Name: "my-skill", Version: "1.0.0", Owners: []string{"alice", "alice"}}
	r := validate.ValidateSkillMetadata(s, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid for duplicate owner")
	}
	var found bool
	for _, f := range r.Findings {
		if f.Code == "duplicate_owner" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected duplicate_owner code, got: %+v", r.Findings)
	}
}

func TestValidateSkillMetadata_ValidOwners(t *testing.T) {
	s := spec.Skill{Name: "my-skill", Version: "1.0.0", Owners: []string{"alice", "platform-team"}}
	r := validate.ValidateSkillMetadata(s, validate.Options{})
	var ownerErr bool
	for _, f := range r.Findings {
		if f.Field == "owners" && f.Severity == validate.SeverityError {
			ownerErr = true
		}
	}
	if ownerErr {
		t.Errorf("expected no owners errors for valid owners list, got: %+v", r.Findings)
	}
}

// ─── tags validation ───────────────────────────────────────────────────────────

func TestValidateSkillMetadata_EmptyTag(t *testing.T) {
	s := spec.Skill{Name: "my-skill", Version: "1.0.0", Tags: []string{"security", ""}}
	r := validate.ValidateSkillMetadata(s, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid for empty tag in tags list")
	}
}

func TestValidateSkillMetadata_DuplicateTag(t *testing.T) {
	s := spec.Skill{Name: "my-skill", Version: "1.0.0", Tags: []string{"security", "security"}}
	r := validate.ValidateSkillMetadata(s, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid for duplicate tag")
	}
	var found bool
	for _, f := range r.Findings {
		if f.Code == "duplicate_tag" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected duplicate_tag code, got: %+v", r.Findings)
	}
}

// ─── entrypoint path safety ────────────────────────────────────────────────────

func TestValidateSkillMetadata_EntrypointTraversal(t *testing.T) {
	cases := []string{
		"../SKILL.md",
		"/etc/SKILL.md",
		"../../SKILL.md",
		"a/../../../SKILL.md",
	}
	for _, ep := range cases {
		s := spec.Skill{Name: "my-skill", Version: "1.0.0", Entrypoint: ep}
		r := validate.ValidateSkillMetadata(s, validate.Options{})
		if r.Valid {
			t.Errorf("expected invalid for traversal entrypoint %q", ep)
		}
	}
}

func TestValidateSkillMetadata_EntrypointValid(t *testing.T) {
	cases := []string{"SKILL.md", "docs/SKILL.md", "nested/path/entry.md"}
	for _, ep := range cases {
		s := spec.Skill{Name: "my-skill", Version: "1.0.0", Entrypoint: ep}
		r := validate.ValidateSkillMetadata(s, validate.Options{})
		var epErr bool
		for _, f := range r.Findings {
			if f.Field == "entrypoint" && f.Severity == validate.SeverityError {
				epErr = true
			}
		}
		if epErr {
			t.Errorf("expected no entrypoint error for safe path %q, got: %+v", ep, r.Findings)
		}
	}
}

// ─── ValidateLockEntry: name and namespace format ──────────────────────────────

func TestValidateLockEntry_InvalidName(t *testing.T) {
	s := validLockedSkill()
	s.Name = "MY_INVALID_NAME"
	r := validate.ValidateLockEntry(s, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid for malformed lock entry name")
	}
}

func TestValidateLockEntry_InvalidNamespace(t *testing.T) {
	s := validLockedSkill()
	s.Namespace = "MY BAD NS"
	r := validate.ValidateLockEntry(s, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid for malformed namespace in lock entry")
	}
}

func TestValidateLockEntry_ValidNamespace(t *testing.T) {
	s := validLockedSkill()
	s.Namespace = "my-org"
	r := validate.ValidateLockEntry(s, validate.Options{})
	if !r.Valid {
		t.Fatalf("expected valid namespace, findings: %+v", r.Findings)
	}
}

func TestValidateLockEntry_UnknownCompatibleWith(t *testing.T) {
	s := validLockedSkill()
	s.CompatibleWith = []spec.Platform{"does-not-exist"}
	r := validate.ValidateLockEntry(s, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid for unknown platform in lock entry compatible_with")
	}
	var found bool
	for _, f := range r.Findings {
		if f.Code == "unknown_platform" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected unknown_platform code, got: %+v", r.Findings)
	}
}

func TestValidateLockEntry_ValidCompatibleWith(t *testing.T) {
	s := validLockedSkill()
	s.CompatibleWith = []spec.Platform{spec.PlatformCodex, spec.PlatformClaudeCode}
	r := validate.ValidateLockEntry(s, validate.Options{})
	if !r.Valid {
		t.Fatalf("expected valid compatible_with, findings: %+v", r.Findings)
	}
}

func TestValidateLockEntry_DuplicateInstalledTo(t *testing.T) {
	s := validLockedSkill()
	s.InstalledTo = []string{".agents/skills/my-skill", ".agents/skills/my-skill"}
	r := validate.ValidateLockEntry(s, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid for duplicate installed_to paths")
	}
	var found bool
	for _, f := range r.Findings {
		if f.Code == "duplicate_path" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected duplicate_path code, got: %+v", r.Findings)
	}
}

func TestValidateLockEntry_UniqueInstalledTo(t *testing.T) {
	s := validLockedSkill()
	s.InstalledTo = []string{".agents/skills/my-skill", ".claude/skills/my-skill"}
	r := validate.ValidateLockEntry(s, validate.Options{})
	if !r.Valid {
		t.Fatalf("expected valid for unique installed_to paths, findings: %+v", r.Findings)
	}
}

// ─── ValidatePackageManifest: new fields ──────────────────────────────────────

func TestValidatePackageManifest_InvalidSpecVersion(t *testing.T) {
	m := validPackageManifest()
	m.SpecVersion = 99
	r := validate.ValidatePackageManifest(m, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid for spec_version != 1")
	}
	var found bool
	for _, f := range r.Findings {
		if f.Code == "invalid_spec_version" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected invalid_spec_version code, got: %+v", r.Findings)
	}
}

func TestValidatePackageManifest_ZeroSpecVersionAllowed(t *testing.T) {
	m := validPackageManifest()
	m.SpecVersion = 0
	r := validate.ValidatePackageManifest(m, validate.Options{})
	var specVersionErr bool
	for _, f := range r.Findings {
		if f.Code == "invalid_spec_version" {
			specVersionErr = true
		}
	}
	if specVersionErr {
		t.Error("spec_version 0 (unset) should not produce an error")
	}
}

func TestValidatePackageManifest_MissingNamespace(t *testing.T) {
	m := validPackageManifest()
	m.Namespace = ""
	r := validate.ValidatePackageManifest(m, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid for missing namespace")
	}
}

func TestValidatePackageManifest_MissingFiles(t *testing.T) {
	m := validPackageManifest()
	m.Files = nil
	r := validate.ValidatePackageManifest(m, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid for nil files")
	}
}

func TestValidatePackageManifest_EmptyFiles(t *testing.T) {
	m := validPackageManifest()
	m.Files = []string{}
	r := validate.ValidatePackageManifest(m, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid for empty files slice")
	}
}

func TestValidatePackageManifest_UnknownPackageType(t *testing.T) {
	m := validPackageManifest()
	m.PackageType = "rpm"
	r := validate.ValidatePackageManifest(m, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid for unknown package_type")
	}
	var found bool
	for _, f := range r.Findings {
		if f.Code == "unknown_package_type" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected unknown_package_type code, got: %+v", r.Findings)
	}
}

func TestValidatePackageManifest_ValidPackageTypes(t *testing.T) {
	for _, pt := range []string{"zip", "tgz"} {
		m := validPackageManifest()
		m.PackageType = pt
		r := validate.ValidatePackageManifest(m, validate.Options{})
		if !r.Valid {
			t.Errorf("expected valid for package_type %q, findings: %+v", pt, r.Findings)
		}
	}
}

func TestValidatePackageManifest_SourceCommitValid(t *testing.T) {
	m := validPackageManifest()
	m.SourceCommit = "a3f1e2b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0"
	r := validate.ValidatePackageManifest(m, validate.Options{})
	if !r.Valid {
		t.Fatalf("expected valid for 40-char source_commit, findings: %+v", r.Findings)
	}
}

func TestValidatePackageManifest_SourceCommitInvalid(t *testing.T) {
	cases := []string{
		"tooshort",
		"UPPERCASE000000000000000000000000000000000",
		"a3f1e2b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0ab", // 42 chars — too long for package manifest
	}
	for _, c := range cases {
		m := validPackageManifest()
		m.SourceCommit = c
		r := validate.ValidatePackageManifest(m, validate.Options{})
		if r.Valid {
			t.Errorf("expected invalid source_commit for %q", c)
		}
	}
}

func TestValidatePackageManifest_UnknownCompatibleWith(t *testing.T) {
	m := validPackageManifest()
	m.CompatibleWith = []spec.Platform{"does-not-exist"}
	r := validate.ValidatePackageManifest(m, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid for unknown platform in package manifest")
	}
	var found bool
	for _, f := range r.Findings {
		if f.Code == "unknown_platform" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected unknown_platform code, got: %+v", r.Findings)
	}
}

func TestValidatePackageManifest_ValidCompatibleWith(t *testing.T) {
	m := validPackageManifest()
	m.CompatibleWith = []spec.Platform{spec.PlatformCodex}
	r := validate.ValidatePackageManifest(m, validate.Options{})
	if !r.Valid {
		t.Fatalf("expected valid compatible_with, findings: %+v", r.Findings)
	}
}

// ─── compatible_with enum in ValidateSkillMetadata ────────────────────────────

func TestValidateSkillMetadata_UnknownPlatform(t *testing.T) {
	s := spec.Skill{
		Name:           "my-skill",
		Version:        "1.0.0",
		Entrypoint:     "SKILL.md",
		CompatibleWith: []spec.Platform{"does-not-exist"},
	}
	r := validate.ValidateSkillMetadata(s, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid for unknown platform in skill compatible_with")
	}
	var found bool
	for _, f := range r.Findings {
		if f.Code == "unknown_platform" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected unknown_platform code, got: %+v", r.Findings)
	}
}

func TestValidateSkillMetadata_ValidPlatform(t *testing.T) {
	s := spec.Skill{
		Name:           "my-skill",
		Version:        "1.0.0",
		Entrypoint:     "SKILL.md",
		CompatibleWith: []spec.Platform{spec.PlatformCodex, spec.PlatformClaudeCode},
	}
	r := validate.ValidateSkillMetadata(s, validate.Options{})
	for _, f := range r.Findings {
		if f.Code == "unknown_platform" {
			t.Errorf("unexpected unknown_platform finding: %+v", f)
		}
	}
}

// ─── platforms uniqueItems in ValidateManifestSkill ───────────────────────────

func TestValidateManifestSkill_DuplicatePlatform(t *testing.T) {
	s := spec.ManifestSkill{
		Name:      "my-skill",
		Platforms: []spec.Platform{spec.PlatformCodex, spec.PlatformCodex},
	}
	r := validate.ValidateManifestSkill(s, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid for duplicate platform in manifest skill")
	}
	var found bool
	for _, f := range r.Findings {
		if f.Code == "duplicate_platform" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected duplicate_platform code, got: %+v", r.Findings)
	}
}

// ─── compatible_with uniqueItems in ValidateLockEntry ─────────────────────────

func TestValidateLockEntry_DuplicateCompatibleWith(t *testing.T) {
	s := validLockedSkill()
	s.CompatibleWith = []spec.Platform{spec.PlatformCodex, spec.PlatformCodex}
	r := validate.ValidateLockEntry(s, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid for duplicate platform in lock entry compatible_with")
	}
	var found bool
	for _, f := range r.Findings {
		if f.Code == "duplicate_platform" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected duplicate_platform code, got: %+v", r.Findings)
	}
}

// ─── installed_to minLength in ValidateLockEntry ──────────────────────────────

func TestValidateLockEntry_EmptyInstalledToPath(t *testing.T) {
	s := validLockedSkill()
	s.InstalledTo = []string{".agents/skills/my-skill", ""}
	r := validate.ValidateLockEntry(s, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid for empty string in installed_to")
	}
}

// ─── non-local registry requires url ─────────────────────────────────────────

func TestValidateRegistryConfig_NonLocalMissingURL(t *testing.T) {
	reg := spec.RegistryConfig{Type: "skillforge"}
	r := validate.ValidateRegistryConfig("my-reg", reg, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid for non-local registry without url")
	}
	var found bool
	for _, f := range r.Findings {
		if f.Field == "url" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected url field error, got: %+v", r.Findings)
	}
}

func TestValidateRegistryConfig_NonLocalWithURL(t *testing.T) {
	reg := spec.RegistryConfig{Type: "skillforge", URL: "https://registry.example.com"}
	r := validate.ValidateRegistryConfig("my-reg", reg, validate.Options{})
	if !r.Valid {
		t.Fatalf("expected valid for non-local registry with url, findings: %+v", r.Findings)
	}
}

// ─── files uniqueItems in ValidatePackageManifest ────────────────────────────

func TestValidatePackageManifest_DuplicateFiles(t *testing.T) {
	m := validPackageManifest()
	m.Files = []string{"SKILL.md", "skill.yaml", "SKILL.md"}
	r := validate.ValidatePackageManifest(m, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid for duplicate file in files list")
	}
	var found bool
	for _, f := range r.Findings {
		if f.Code == "duplicate_file" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected duplicate_file code, got: %+v", r.Findings)
	}
}

func TestValidatePackageManifest_UniqueFiles(t *testing.T) {
	m := validPackageManifest()
	m.Files = []string{"SKILL.md", "skill.yaml", "README.md"}
	r := validate.ValidatePackageManifest(m, validate.Options{})
	if !r.Valid {
		t.Fatalf("expected valid for unique files list, findings: %+v", r.Findings)
	}
}

// ─── compatible_with uniqueItems in ValidatePackageManifest ──────────────────

func TestValidatePackageManifest_DuplicateCompatibleWith(t *testing.T) {
	m := validPackageManifest()
	m.CompatibleWith = []spec.Platform{spec.PlatformCodex, spec.PlatformCodex}
	r := validate.ValidatePackageManifest(m, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid for duplicate platform in package manifest")
	}
	var found bool
	for _, f := range r.Findings {
		if f.Code == "duplicate_platform" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected duplicate_platform code, got: %+v", r.Findings)
	}
}

// ─── ValidatePackageManifest: sha256 required ────────────────────────────────

// skillspec package-manifest.schema.json: sha256 is optional, because manifest.json is inside the archive whose digest it would have to
// carry (the schema used to require it, which no packager can satisfy; skpm never wrote it). A malformed value is still an error.
func TestValidatePackageManifest_SHA256OptionalButWellFormed(t *testing.T) {
	m := validPackageManifest()
	m.SHA256 = ""
	if r := validate.ValidatePackageManifest(m, validate.Options{}); !r.Valid {
		t.Fatalf("a manifest without sha256 (what skpm writes) must be valid, got: %+v", r.Findings)
	}
	m.SHA256 = "sha256:" + strings.Repeat("a", 64)
	r := validate.ValidatePackageManifest(m, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid for a malformed sha256")
	}
	var found bool
	for _, f := range r.Findings {
		if containsStr(f.Field, "sha256") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected sha256 finding, got: %+v", r.Findings)
	}
}

func TestValidatePackageManifest_PreReleaseIsValidSemVer(t *testing.T) {
	m := validPackageManifest()
	m.Version = "1.1.0-rc.1"
	if r := validate.ValidatePackageManifest(m, validate.Options{Strict: true}); !r.Valid {
		t.Fatalf("a pre-release package version must be valid, got: %+v", r.Findings)
	}
	m.Version = "1.1.0-rc.01"
	if r := validate.ValidatePackageManifest(m, validate.Options{Strict: true}); r.Valid {
		t.Fatal("a malformed pre-release must be invalid")
	}
}

// ─── ValidatePackageManifest: spec_version=0 warning ────────────────────────

func TestValidatePackageManifest_SpecVersionZeroWarns(t *testing.T) {
	m := validPackageManifest()
	m.SpecVersion = 0
	r := validate.ValidatePackageManifest(m, validate.Options{})
	if !r.Valid {
		t.Fatalf("expected valid (warnings only), findings: %+v", r.Findings)
	}
	var warned bool
	for _, f := range r.Findings {
		if f.Field == "spec_version" && f.Severity == "warning" {
			warned = true
		}
	}
	if !warned {
		t.Errorf("expected spec_version warning for SpecVersion=0, got: %+v", r.Findings)
	}
}

func TestValidatePackageManifest_SpecVersionOneNoWarning(t *testing.T) {
	r := validate.ValidatePackageManifest(validPackageManifest(), validate.Options{})
	if !r.Valid {
		t.Fatalf("expected valid, findings: %+v", r.Findings)
	}
	for _, f := range r.Findings {
		if f.Field == "spec_version" {
			t.Errorf("unexpected spec_version finding: %+v", f)
		}
	}
}

// ─── ValidateManifest (composite) ───────────────────────────────────────────

func validAgentSkillsManifest() spec.AgentSkillsManifest {
	return spec.AgentSkillsManifest{
		Version: 1,
		Registries: map[string]spec.RegistryConfig{
			"main": {Type: "skillforge", URL: "https://registry.example.com"},
		},
		Skills: []spec.ManifestSkill{
			{Name: "skill-a", Namespace: "default"},
		},
	}
}

func TestValidateManifest_Valid(t *testing.T) {
	r := validate.ValidateManifest(validAgentSkillsManifest(), validate.Options{})
	if !r.Valid {
		t.Fatalf("expected valid, findings: %+v", r.Findings)
	}
}

func TestValidateManifest_InvalidRegistryType(t *testing.T) {
	m := validAgentSkillsManifest()
	m.Registries["main"] = spec.RegistryConfig{Type: "nosuchtype", URL: "https://registry.example.com"}
	r := validate.ValidateManifest(m, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid for unknown registry type")
	}
}

func TestValidateManifest_NonLocalRegistryMissingURL(t *testing.T) {
	m := validAgentSkillsManifest()
	m.Registries["main"] = spec.RegistryConfig{Type: "skillforge"}
	r := validate.ValidateManifest(m, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid when non-local registry has no url")
	}
	var found bool
	for _, f := range r.Findings {
		if containsStr(f.Field, "url") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected url finding, got: %+v", r.Findings)
	}
}

func TestValidateManifest_InvalidSkillName(t *testing.T) {
	m := validAgentSkillsManifest()
	m.Skills = []spec.ManifestSkill{{Name: "BAD NAME"}}
	r := validate.ValidateManifest(m, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid for bad skill name")
	}
	var found bool
	for _, f := range r.Findings {
		if containsStr(f.Field, "skills[0]") && containsStr(f.Field, "name") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected skills[0].name finding, got: %+v", r.Findings)
	}
}

func TestValidateManifest_FieldPathPrefixed(t *testing.T) {
	m := validAgentSkillsManifest()
	m.Skills = []spec.ManifestSkill{{Name: ""}}
	r := validate.ValidateManifest(m, validate.Options{})
	for _, f := range r.Findings {
		if containsStr(f.Message, "name") {
			// structural error from ValidateManifestBasic propagates at "manifest" field
			return
		}
	}
	// ValidateManifestSkill also catches it
	for _, f := range r.Findings {
		if containsStr(f.Field, "skills[0]") {
			return
		}
	}
	t.Errorf("expected prefixed finding for empty skill name, got: %+v", r.Findings)
}

// ─── ValidateLock (composite) ────────────────────────────────────────────────

func validAgentSkillsLock() spec.AgentSkillsLock {
	return spec.AgentSkillsLock{
		Version:     1,
		GeneratedBy: "skpm/2.0.0",
		Skills: []spec.LockedSkill{
			{
				Name:      "skill-a",
				Namespace: "default",
				Version:   "1.0.0",
				Source:    "skillforge:default/skill-a@1.0.0",
				SHA256:    validSHA,
			},
		},
	}
}

func TestValidateLock_Valid(t *testing.T) {
	r := validate.ValidateLock(validAgentSkillsLock(), validate.Options{})
	if !r.Valid {
		t.Fatalf("expected valid, findings: %+v", r.Findings)
	}
}

func TestValidateLock_MissingSHA256(t *testing.T) {
	lock := validAgentSkillsLock()
	lock.Skills[0].SHA256 = ""
	r := validate.ValidateLock(lock, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid when sha256 is empty")
	}
	var found bool
	for _, f := range r.Findings {
		if containsStr(f.Field, "sha256") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected sha256 finding, got: %+v", r.Findings)
	}
}

func TestValidateLock_FieldPathPrefixed(t *testing.T) {
	lock := validAgentSkillsLock()
	lock.Skills[0].SHA256 = "tooshort"
	r := validate.ValidateLock(lock, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid for bad sha256")
	}
	var found bool
	for _, f := range r.Findings {
		if containsStr(f.Field, "skills[0]") && containsStr(f.Field, "sha256") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected skills[0].sha256 finding, got: %+v", r.Findings)
	}
}

func TestValidateLock_MultipleEntries(t *testing.T) {
	lock := validAgentSkillsLock()
	lock.Skills = append(lock.Skills, spec.LockedSkill{
		Name:      "skill-b",
		Namespace: "default",
		Version:   "2.0.0",
		Source:    "skillforge:default/skill-b@2.0.0",
		SHA256:    validSHA,
	})
	r := validate.ValidateLock(lock, validate.Options{})
	if !r.Valid {
		t.Fatalf("expected valid for two good entries, findings: %+v", r.Findings)
	}
}

func TestValidateLock_SecondEntryInvalid(t *testing.T) {
	lock := validAgentSkillsLock()
	lock.Skills = append(lock.Skills, spec.LockedSkill{
		Name:    "skill-b",
		Version: "1.0.0",
		Source:  "skillforge:default/skill-b@1.0.0",
		SHA256:  "", // missing
	})
	r := validate.ValidateLock(lock, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid when second entry has no sha256")
	}
	var found bool
	for _, f := range r.Findings {
		if containsStr(f.Field, "skills[1]") && containsStr(f.Field, "sha256") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected skills[1].sha256 finding, got: %+v", r.Findings)
	}
}

// ─── Gap 2: ValidateLock version field ───────────────────────────────────────

func TestValidateLock_VersionOneValid(t *testing.T) {
	r := validate.ValidateLock(validAgentSkillsLock(), validate.Options{})
	if !r.Valid {
		t.Fatalf("expected valid, findings: %+v", r.Findings)
	}
	for _, f := range r.Findings {
		if f.Field == "version" {
			t.Errorf("unexpected version finding: %+v", f)
		}
	}
}

func TestValidateLock_VersionZeroWarns(t *testing.T) {
	lock := validAgentSkillsLock()
	lock.Version = 0
	r := validate.ValidateLock(lock, validate.Options{})
	if !r.Valid {
		t.Fatalf("expected valid (warnings only), findings: %+v", r.Findings)
	}
	var warned bool
	for _, f := range r.Findings {
		if f.Field == "version" && f.Severity == "warning" {
			warned = true
		}
	}
	if !warned {
		t.Errorf("expected version warning for lock.Version=0, got: %+v", r.Findings)
	}
}

func TestValidateLock_VersionInvalidErrors(t *testing.T) {
	lock := validAgentSkillsLock()
	lock.Version = 99
	r := validate.ValidateLock(lock, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid for lock version 99")
	}
	var found bool
	for _, f := range r.Findings {
		if f.Field == "version" && f.Code == "invalid_lock_version" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected invalid_lock_version code, got: %+v", r.Findings)
	}
}

// ─── Gap 3: ValidateLockEntry allows pre-release versions ────────────────────

func TestValidateLockEntry_PrereleaseVersionAllowed(t *testing.T) {
	s := validLockedSkill()
	s.Version = "2.0.0-beta.1"
	r := validate.ValidateLockEntry(s, validate.Options{})
	if !r.Valid {
		t.Fatalf("expected pre-release version to be valid per schema, findings: %+v", r.Findings)
	}
}

func TestValidateLockEntry_RangeVersionRejected(t *testing.T) {
	s := validLockedSkill()
	s.Version = "^1.0.0"
	r := validate.ValidateLockEntry(s, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid for range version in lockfile")
	}
}

func TestValidateLockEntry_LatestVersionRejected(t *testing.T) {
	s := validLockedSkill()
	s.Version = "latest"
	r := validate.ValidateLockEntry(s, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid for 'latest' in lockfile")
	}
}

// ─── Gap 4: ValidatePackageManifest entrypoint is optional ───────────────────

func TestValidatePackageManifest_MissingEntrypointWarns(t *testing.T) {
	m := validPackageManifest()
	m.Entrypoint = ""
	r := validate.ValidatePackageManifest(m, validate.Options{})
	if !r.Valid {
		t.Fatalf("expected valid (warning only) when entrypoint is absent, findings: %+v", r.Findings)
	}
	var warned bool
	for _, f := range r.Findings {
		if containsStr(f.Field, "entrypoint") && f.Severity == "warning" {
			warned = true
		}
	}
	if !warned {
		t.Errorf("expected entrypoint warning, got: %+v", r.Findings)
	}
}

// ─── Gap 5: ValidatePackageManifest files items minLength 1 ──────────────────

func TestValidatePackageManifest_EmptyFileItem(t *testing.T) {
	m := validPackageManifest()
	m.Files = []string{"SKILL.md", ""}
	r := validate.ValidatePackageManifest(m, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid when files contains an empty string")
	}
	var found bool
	for _, f := range r.Findings {
		if containsStr(f.Field, "files") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected files finding, got: %+v", r.Findings)
	}
}

// ─── Gap 6: ValidateManifest warns on version=0 ──────────────────────────────

func TestValidateManifest_VersionZeroWarns(t *testing.T) {
	m := validAgentSkillsManifest()
	m.Version = 0
	r := validate.ValidateManifest(m, validate.Options{})
	if !r.Valid {
		t.Fatalf("expected valid (warning only) for manifest version=0, findings: %+v", r.Findings)
	}
	var warned bool
	for _, f := range r.Findings {
		if f.Field == "version" && f.Severity == "warning" {
			warned = true
		}
	}
	if !warned {
		t.Errorf("expected version warning for manifest.Version=0, got: %+v", r.Findings)
	}
}

func TestValidateManifest_VersionOneNoWarning(t *testing.T) {
	r := validate.ValidateManifest(validAgentSkillsManifest(), validate.Options{})
	if !r.Valid {
		t.Fatalf("expected valid, findings: %+v", r.Findings)
	}
	for _, f := range r.Findings {
		if f.Field == "version" {
			t.Errorf("unexpected version finding for manifest.Version=1: %+v", f)
		}
	}
}

// ─── Gap 1: ValidatePackageManifest allows pre-release versions ───────────────

func TestValidatePackageManifest_PrereleaseVersionAllowed(t *testing.T) {
	m := validPackageManifest()
	m.Version = "1.0.0-beta.1"
	r := validate.ValidatePackageManifest(m, validate.Options{})
	if !r.Valid {
		t.Fatalf("expected pre-release version to be valid per schema, findings: %+v", r.Findings)
	}
}

func TestValidatePackageManifest_NonSemVerVersionRejected(t *testing.T) {
	m := validPackageManifest()
	m.Version = "not-a-version"
	r := validate.ValidatePackageManifest(m, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid for non-SemVer version string")
	}
}

// ─── Gap 2: ValidateRegistryConfig auth credentials without type ──────────────

func TestValidateRegistryConfig_AuthCredentialsWithoutType(t *testing.T) {
	reg := spec.RegistryConfig{
		Type: "skillforge",
		URL:  "https://registry.example.com",
		Auth: spec.AuthConfig{TokenEnv: "MY_TOKEN"}, // no Type
	}
	r := validate.ValidateRegistryConfig("my-reg", reg, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid: auth credentials set without auth type")
	}
	var found bool
	for _, f := range r.Findings {
		if containsStr(f.Field, "auth.type") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected auth.type finding, got: %+v", r.Findings)
	}
}

func TestValidateRegistryConfig_NoAuthNoError(t *testing.T) {
	reg := spec.RegistryConfig{
		Type: "skillforge",
		URL:  "https://registry.example.com",
	}
	r := validate.ValidateRegistryConfig("my-reg", reg, validate.Options{})
	if !r.Valid {
		t.Fatalf("expected valid when no auth is configured, findings: %+v", r.Findings)
	}
}

// ─── Gap 3: ValidateRegistryConfig rejects inline credentials ────────────────

func TestValidateRegistryConfig_InlineTokenRejected(t *testing.T) {
	reg := spec.RegistryConfig{
		Type: "skillforge",
		URL:  "https://registry.example.com",
		Auth: spec.AuthConfig{Type: "bearer", Token: "literal-secret"},
	}
	r := validate.ValidateRegistryConfig("my-reg", reg, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid: inline token not allowed, use token_env")
	}
	var found bool
	for _, f := range r.Findings {
		if containsStr(f.Field, "auth.token") && !containsStr(f.Field, "auth.token_env") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected auth.token finding, got: %+v", r.Findings)
	}
}

func TestValidateRegistryConfig_InlineUsernameRejected(t *testing.T) {
	reg := spec.RegistryConfig{
		Type: "skillforge",
		URL:  "https://registry.example.com",
		Auth: spec.AuthConfig{Type: "basic", Username: "alice", PasswordEnv: "PASS"},
	}
	r := validate.ValidateRegistryConfig("my-reg", reg, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid: inline username not allowed, use username_env")
	}
	var found bool
	for _, f := range r.Findings {
		if containsStr(f.Field, "auth.username") && !containsStr(f.Field, "auth.username_env") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected auth.username finding, got: %+v", r.Findings)
	}
}

func TestValidateRegistryConfig_InlinePasswordRejected(t *testing.T) {
	reg := spec.RegistryConfig{
		Type: "skillforge",
		URL:  "https://registry.example.com",
		Auth: spec.AuthConfig{Type: "basic", UsernameEnv: "USER", Password: "secret"},
	}
	r := validate.ValidateRegistryConfig("my-reg", reg, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid: inline password not allowed, use password_env")
	}
	var found bool
	for _, f := range r.Findings {
		if containsStr(f.Field, "auth.password") && !containsStr(f.Field, "auth.password_env") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected auth.password finding, got: %+v", r.Findings)
	}
}

func TestValidateRegistryConfig_BearerWithInlineAndEnv(t *testing.T) {
	// token_env is required; token inline is rejected even when token_env also present
	reg := spec.RegistryConfig{
		Type: "skillforge",
		URL:  "https://registry.example.com",
		Auth: spec.AuthConfig{Type: "bearer", Token: "literal", TokenEnv: "MY_TOKEN"},
	}
	r := validate.ValidateRegistryConfig("my-reg", reg, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid: inline token present alongside token_env")
	}
}

// ─── ValidateRegistryConfig: type required ────────────────────────────────────

func TestValidateRegistryConfig_EmptyTypeErrors(t *testing.T) {
	reg := spec.RegistryConfig{URL: "https://registry.example.com"}
	r := validate.ValidateRegistryConfig("my-reg", reg, validate.Options{})
	if r.Valid {
		t.Fatal("expected invalid: registry type must not be empty")
	}
	var found bool
	for _, f := range r.Findings {
		if f.Field == "type" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected type finding, got: %+v", r.Findings)
	}
}

// ─── tree_digest (skillspec docs/lockfile.md) ────────────────────────────────

const validTreeDigest = "sha256:0dc5d8a2fb332ca98a49a9d5ec09d1bf0c87a6e85a9c9ebac74e35ffdb6f45c8"

func hasFinding(r validate.Result, field, code string) bool {
	for _, f := range r.Findings {
		if f.Field == field && f.Code == code && f.Severity == "error" {
			return true
		}
	}
	return false
}

func TestValidateLock_V1WithAndWithoutTreeDigest(t *testing.T) {
	lock := validAgentSkillsLock()
	if r := validate.ValidateLock(lock, validate.Options{}); !r.Valid {
		t.Fatalf("v1 without tree_digest: %+v", r.Findings)
	}
	lock.Skills[0].TreeDigest = validTreeDigest
	if r := validate.ValidateLock(lock, validate.Options{}); !r.Valid {
		t.Fatalf("v1 with tree_digest: %+v", r.Findings)
	}
}

func TestValidateLock_V2RequiresTreeDigest(t *testing.T) {
	lock := validAgentSkillsLock()
	lock.Version = 2
	r := validate.ValidateLock(lock, validate.Options{})
	if r.Valid || !hasFinding(r, "skills[0].tree_digest", "missing_tree_digest") {
		t.Fatalf("expected missing_tree_digest, got: %+v", r.Findings)
	}
	lock.Skills[0].TreeDigest = validTreeDigest
	if r := validate.ValidateLock(lock, validate.Options{}); !r.Valid {
		t.Fatalf("v2 with tree_digest: %+v", r.Findings)
	}
}

func TestValidateLock_InvalidTreeDigest(t *testing.T) {
	for _, bad := range []string{
		strings.TrimPrefix(validTreeDigest, "sha256:"),
		strings.ToUpper(validTreeDigest),
		validTreeDigest[:70],
		"sha512:" + strings.TrimPrefix(validTreeDigest, "sha256:"),
	} {
		for _, v := range []int{1, 2} {
			lock := validAgentSkillsLock()
			lock.Version = v
			lock.Skills[0].TreeDigest = bad
			r := validate.ValidateLock(lock, validate.Options{})
			if r.Valid || !hasFinding(r, "skills[0].tree_digest", "invalid_tree_digest") {
				t.Errorf("version %d tree_digest %q: expected invalid_tree_digest, got %+v", v, bad, r.Findings)
			}
		}
	}
}

func TestValidateLock_Version3Invalid(t *testing.T) {
	lock := validAgentSkillsLock()
	lock.Version = 3
	lock.Skills[0].TreeDigest = validTreeDigest
	r := validate.ValidateLock(lock, validate.Options{})
	if r.Valid || !hasFinding(r, "version", "invalid_lock_version") {
		t.Fatalf("expected invalid_lock_version, got %+v", r.Findings)
	}
}
