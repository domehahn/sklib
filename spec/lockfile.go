package spec

import (
	"encoding/hex"
	"fmt"
	"strings"
)

// AgentSkillsLock is the Go model for agent-skills.lock.yaml.
type AgentSkillsLock struct {
	Version     int               `json:"version" yaml:"version"`
	GeneratedBy string            `json:"generated_by,omitempty" yaml:"generated_by,omitempty"`
	ResolvedAt  string            `json:"resolved_at,omitempty" yaml:"resolved_at,omitempty"`
	Skills      []LockedSkill     `json:"skills" yaml:"skills"`
}

// LockedSkill is a fully resolved skill entry in the lockfile.
type LockedSkill struct {
	Namespace      string            `json:"namespace,omitempty" yaml:"namespace,omitempty"`
	Name           string            `json:"name" yaml:"name"`
	Version        string            `json:"version" yaml:"version"`
	Constraint     string            `json:"constraint,omitempty" yaml:"constraint,omitempty"`
	Source         string            `json:"source" yaml:"source"`
	RegistryType   string            `json:"registry_type,omitempty" yaml:"registry_type,omitempty"`
	RegistryURL    string            `json:"registry_url,omitempty" yaml:"registry_url,omitempty"`
	Artifact       string            `json:"artifact,omitempty" yaml:"artifact,omitempty"`
	DownloadURL    string            `json:"download_url,omitempty" yaml:"download_url,omitempty"`
	SHA256         string            `json:"sha256" yaml:"sha256"`
	// TreeDigest is the tree digest of the UNPACKED package (skillspec docs/tree-digest.md): "sha256:" + 64 lowercase hex. It is what skil
	// signs as subject.tree_digest and skgate admits as artifact_digest, and what skpm, skrun and skwatch recompute over the installed
	// directory. Optional in a version 1 lockfile, required in every entry of a version 2 lockfile (skillspec docs/lockfile.md).
	TreeDigest     string            `json:"tree_digest,omitempty" yaml:"tree_digest,omitempty"`
	PackageType    string            `json:"package_type,omitempty" yaml:"package_type,omitempty"`
	CompatibleWith []Platform        `json:"compatible_with,omitempty" yaml:"compatible_with,omitempty"`
	InstalledTo    []string          `json:"installed_to,omitempty" yaml:"installed_to,omitempty"`
	SourceCommit   string            `json:"source_commit,omitempty" yaml:"source_commit,omitempty"`
	Signature      string            `json:"signature,omitempty" yaml:"signature,omitempty"`
	Provenance     string            `json:"provenance,omitempty" yaml:"provenance,omitempty"`
	Metadata       map[string]string `json:"metadata,omitempty" yaml:"metadata,omitempty"`
}

// Lockfile format versions (skillspec schemas/agent-skills-lock.schema.json).
const (
	// LockVersion1 is the legacy lockfile: tree_digest is optional.
	LockVersion1 = 1
	// LockVersion2 requires tree_digest in every entry. A writer that records any tree digest must write this version.
	LockVersion2 = 2
)

// TreeDigestPrefix is the algorithm prefix every tree digest carries.
const TreeDigestPrefix = "sha256:"

// KnownPackageTypes lists all supported package type identifiers.
var KnownPackageTypes = []string{"zip", "tgz"}

// IsKnownPackageType returns true if t is a recognized package type.
func IsKnownPackageType(t string) bool {
	lower := strings.ToLower(t)
	for _, k := range KnownPackageTypes {
		if k == lower {
			return true
		}
	}
	return false
}

// ValidateSHA256 returns an error if value is not a valid lowercase hex SHA-256 digest (64 chars).
func ValidateSHA256(value string) error {
	if value == "" {
		return fmt.Errorf("sha256 must not be empty")
	}
	if len(value) != 64 {
		return fmt.Errorf("sha256 must be 64 hex characters, got %d", len(value))
	}
	if value != strings.ToLower(value) {
		return fmt.Errorf("sha256 must be lowercase hex")
	}
	if _, err := hex.DecodeString(value); err != nil {
		return fmt.Errorf("sha256 is not valid hex: %w", err)
	}
	return nil
}

// ValidateTreeDigest returns an error unless value is a tree digest in the only accepted form: "sha256:" followed by exactly 64 lowercase
// hexadecimal characters. Nothing is normalized: uppercase hex, a missing or different prefix and surrounding whitespace are errors.
func ValidateTreeDigest(value string) error {
	if value == "" {
		return fmt.Errorf("tree_digest must not be empty")
	}
	hexPart, ok := strings.CutPrefix(value, TreeDigestPrefix)
	if !ok {
		return fmt.Errorf("tree_digest must start with %q", TreeDigestPrefix)
	}
	if len(hexPart) != 64 {
		return fmt.Errorf("tree_digest must have 64 hex characters after %q, got %d", TreeDigestPrefix, len(hexPart))
	}
	for _, c := range hexPart {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return fmt.Errorf("tree_digest must be lowercase hex after %q", TreeDigestPrefix)
		}
	}
	return nil
}

// IsKnownLockVersion reports whether v is a lockfile format version this library understands.
func IsKnownLockVersion(v int) bool { return v == LockVersion1 || v == LockVersion2 }

// ValidateLockBasic performs structural validation of an AgentSkillsLock.
// Locked versions must be exact SemVer (stable or pre-release), not ranges or "latest".
// A tree_digest, when present, must be valid; a version 2 lockfile requires it in every entry. A version greater than 2 is refused
// (version 0, unset, is left to callers for backward compatibility).
func ValidateLockBasic(lock AgentSkillsLock) error {
	if lock.Version != 0 && !IsKnownLockVersion(lock.Version) {
		return fmt.Errorf("lock version must be %d or %d, got %d", LockVersion1, LockVersion2, lock.Version)
	}
	for i, s := range lock.Skills {
		if s.Name == "" {
			return fmt.Errorf("skills[%d]: name must not be empty", i)
		}
		if s.Version == "" {
			return fmt.Errorf("skills[%d] %q: version must not be empty", i, s.Name)
		}
		if !IsSemVer(s.Version) {
			return fmt.Errorf("skills[%d] %q: version %q must be exact SemVer (no ranges or 'latest')", i, s.Name, s.Version)
		}
		if s.Source == "" {
			return fmt.Errorf("skills[%d] %q: source must not be empty", i, s.Name)
		}
		if err := ValidateSHA256(s.SHA256); err != nil {
			return fmt.Errorf("skills[%d] %q: %w", i, s.Name, err)
		}
		if s.TreeDigest != "" || lock.Version >= LockVersion2 {
			if err := ValidateTreeDigest(s.TreeDigest); err != nil {
				return fmt.Errorf("skills[%d] %q: %w", i, s.Name, err)
			}
		}
	}
	return nil
}
