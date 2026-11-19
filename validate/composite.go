package validate

import (
	"fmt"

	"github.com/domehahn/sklib/spec"
)

// ValidateManifest runs full validation on an AgentSkillsManifest: structural checks
// (spec.ValidateManifestBasic), per-registry deep checks, and per-skill checks.
func ValidateManifest(m spec.AgentSkillsManifest, opts Options) Result {
	var r Result

	// schema const: 1 — warn on unset (0) before Basic validates the rest
	if m.Version == 0 {
		r.AddWarning("version", "version is unset; expected 1")
	}

	if err := spec.ValidateManifestBasic(m); err != nil {
		r.AddError("manifest", err.Error())
	}

	for alias, reg := range m.Registries {
		sub := ValidateRegistryConfig(alias, reg, opts)
		for _, f := range sub.Findings {
			f.Field = fmt.Sprintf("registries.%s.%s", alias, f.Field)
			r.Findings = append(r.Findings, f)
		}
	}

	for i, s := range m.Skills {
		sub := ValidateManifestSkill(s, opts)
		for _, f := range sub.Findings {
			f.Field = fmt.Sprintf("skills[%d].%s", i, f.Field)
			r.Findings = append(r.Findings, f)
		}
	}

	r.Finalize()
	return r
}

// ValidateLock runs full validation on an AgentSkillsLock: per-entry deep checks.
func ValidateLock(lock spec.AgentSkillsLock, opts Options) Result {
	var r Result

	// schema const: 1
	switch lock.Version {
	case 1:
		// valid
	case 0:
		r.AddWarning("version", "version is unset; expected 1")
	default:
		r.AddErrorCode("version", "invalid_lock_version",
			fmt.Sprintf("lock version must be 1, got %d", lock.Version))
	}

	for i, s := range lock.Skills {
		sub := ValidateLockEntry(s, opts)
		for _, f := range sub.Findings {
			f.Field = fmt.Sprintf("skills[%d].%s", i, f.Field)
			r.Findings = append(r.Findings, f)
		}
	}

	r.Finalize()
	return r
}
