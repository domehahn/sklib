package spec

import (
	"slices"
	"strings"
)

// The skillspec pre-release contract (docs/prerelease.md, contract version 1) as a shared helper. Unlike IsSemVer, a skill version accepts
// neither a leading "v" nor build metadata: one version names one immutable artifact.

// Contract reason codes (skillspec docs/prerelease.md, section 6).
const (
	VersionAdmit               = "admit"
	VersionInvalid             = "version-invalid"
	VersionMissing             = "version-missing"
	PrereleaseInProduction     = "prerelease-in-production"
	PrereleaseNotAuthorized    = "prerelease-not-authorized"
	ConfigProductionAuthorized = "config-production-authorized"
	EvidenceVersionMismatch    = "evidence-version-mismatch"
	EvidenceVersionUnsigned    = "evidence-version-unsigned"
)

// ProductionEnvironmentNames are the environment names that denote production (trimmed, case-insensitive).
var ProductionEnvironmentNames = []string{"production", "prod"}

// IsProductionEnvironment reports whether env names production.
func IsProductionEnvironment(env string) bool {
	return slices.Contains(ProductionEnvironmentNames, strings.ToLower(strings.TrimSpace(env)))
}

// IsSkillVersion reports whether value is a skill version: strict SemVer 2.0.0, no leading "v", no build metadata.
func IsSkillVersion(value string) bool {
	if value == "" || value[0] == 'v' || strings.TrimSpace(value) != value {
		return false
	}
	parts, err := parseSemVerParts(value)
	return err == nil && parts.buildMeta == "" && !strings.Contains(value, "+")
}

// VersionAdmission is one admission question of the contract.
type VersionAdmission struct {
	Version              string
	Environment          string
	Authorized           []string // non-production environments authorized for pre-releases (operator configuration)
	ProductionMode       bool
	SignedVersion        string // the version in signed evidence; "" when the evidence carries none
	RequireSignedVersion bool
}

// Decide returns VersionAdmit or the first failing reason code, in the order of the contract: configuration, missing version, grammar,
// production, authorization, signed version.
func (a VersionAdmission) Decide() string {
	if slices.ContainsFunc(a.Authorized, IsProductionEnvironment) {
		return ConfigProductionAuthorized
	}
	prod := a.ProductionMode || IsProductionEnvironment(a.Environment)
	if a.Version == "" {
		if prod {
			return VersionMissing
		}
		return VersionAdmit
	}
	if !IsSkillVersion(a.Version) {
		return VersionInvalid
	}
	if IsPreRelease(a.Version) {
		if prod {
			return PrereleaseInProduction
		}
		if !slices.Contains(a.Authorized, a.Environment) {
			return PrereleaseNotAuthorized
		}
	}
	if a.SignedVersion != "" && a.SignedVersion != a.Version {
		return EvidenceVersionMismatch
	}
	if a.SignedVersion == "" && a.RequireSignedVersion {
		return EvidenceVersionUnsigned
	}
	return VersionAdmit
}
