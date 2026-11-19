package spec_test

import (
	"strings"
	"testing"

	"github.com/domehahn/sklib/spec"
)

func validFrontmatter() spec.SkillMDFrontmatter {
	return spec.SkillMDFrontmatter{
		Name:         "security-reviewer",
		Description:  "Review code for security issues.",
		Version:      "1.0.0",
		Since:        "2026-01-01",
		LastModified: "2026-06-12",
		Authors:      []string{"platform-engineering"},
		Stability:    spec.StabilityExperimental,
		MinPlatformVer: map[string]string{
			"codex": "unknown",
		},
		Changelog: []spec.SkillMDChangelogEntry{
			{Version: "1.0.0", Date: "2026-06-12", Change: "Initial release"},
		},
	}
}

func TestValidateSkillMDFrontmatter_Valid(t *testing.T) {
	errs := spec.ValidateSkillMDFrontmatter(validFrontmatter())
	if len(errs) != 0 {
		t.Fatalf("expected no errors for valid frontmatter, got: %v", errs)
	}
}

func TestValidateSkillMDFrontmatter_MissingRequired(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*spec.SkillMDFrontmatter)
		want   string
	}{
		{"missing name", func(fm *spec.SkillMDFrontmatter) { fm.Name = "" }, "missing required field: name"},
		{"missing description", func(fm *spec.SkillMDFrontmatter) { fm.Description = "" }, "missing required field: description"},
		{"missing version", func(fm *spec.SkillMDFrontmatter) { fm.Version = "" }, "missing required field: version"},
		{"version with v prefix", func(fm *spec.SkillMDFrontmatter) { fm.Version = "v1.0.0" }, "not valid SemVer"},
		{"invalid semver", func(fm *spec.SkillMDFrontmatter) { fm.Version = "not-semver" }, "not valid SemVer"},
		{"missing since", func(fm *spec.SkillMDFrontmatter) { fm.Since = "" }, "missing required field: since"},
		{"since bad format", func(fm *spec.SkillMDFrontmatter) { fm.Since = "01/01/2026" }, "YYYY-MM-DD"},
		{"missing last_modified", func(fm *spec.SkillMDFrontmatter) { fm.LastModified = "" }, "missing required field: last_modified"},
		{"last_modified bad format", func(fm *spec.SkillMDFrontmatter) { fm.LastModified = "2026/06/12" }, "YYYY-MM-DD"},
		{"no authors", func(fm *spec.SkillMDFrontmatter) { fm.Authors = nil }, "missing required field: authors"},
		{"missing stability", func(fm *spec.SkillMDFrontmatter) { fm.Stability = "" }, "missing required field: stability"},
		{"invalid stability", func(fm *spec.SkillMDFrontmatter) { fm.Stability = "beta" }, "invalid stability value"},
		{"no min_platform_version", func(fm *spec.SkillMDFrontmatter) { fm.MinPlatformVer = nil }, "missing required field: min_platform_version"},
		{"no changelog", func(fm *spec.SkillMDFrontmatter) { fm.Changelog = nil }, "missing required field: changelog"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fm := validFrontmatter()
			tc.mutate(&fm)
			errs := spec.ValidateSkillMDFrontmatter(fm)
			found := false
			for _, e := range errs {
				if strings.Contains(e, tc.want) {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("expected error containing %q, got: %v", tc.want, errs)
			}
		})
	}
}

func TestValidateSkillMDFrontmatter_SinceAfterLastModified(t *testing.T) {
	fm := validFrontmatter()
	fm.Since = "2030-01-01"
	fm.LastModified = "2026-06-12"
	errs := spec.ValidateSkillMDFrontmatter(fm)
	found := false
	for _, e := range errs {
		if strings.Contains(e, "since must not be later than last_modified") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected since > last_modified error, got: %v", errs)
	}
}

func TestValidateSkillMDFrontmatter_VersionMismatch(t *testing.T) {
	fm := validFrontmatter()
	fm.Changelog[0].Version = "2.0.0"
	errs := spec.ValidateSkillMDFrontmatter(fm)
	found := false
	for _, e := range errs {
		if strings.Contains(e, "version mismatch") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected version mismatch error, got: %v", errs)
	}
}

func TestValidateSkillMDFrontmatter_DeprecatedRules(t *testing.T) {
	// deprecated stability requires deprecated_since.
	fm := validFrontmatter()
	fm.Stability = spec.StabilityDeprecated
	errs := spec.ValidateSkillMDFrontmatter(fm)
	found := false
	for _, e := range errs {
		if strings.Contains(e, "deprecated_since") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected deprecated_since error, got: %v", errs)
	}

	// With deprecated_since set but bad format.
	fm.DeprecatedSince = "not-a-date"
	errs = spec.ValidateSkillMDFrontmatter(fm)
	found = false
	for _, e := range errs {
		if strings.Contains(e, "deprecated_since must use YYYY-MM-DD") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected bad deprecated_since format error, got: %v", errs)
	}
}

func TestValidateSkillMDFrontmatter_ChangelogEntryValidation(t *testing.T) {
	cases := []struct {
		name   string
		entry  spec.SkillMDChangelogEntry
		errStr string
	}{
		{"missing entry version", spec.SkillMDChangelogEntry{Date: "2026-06-12", Change: "ok"}, "changelog entry version is missing"},
		{"entry version with v", spec.SkillMDChangelogEntry{Version: "v1.0.0", Date: "2026-06-12", Change: "ok"}, "not valid SemVer"},
		{"missing entry date", spec.SkillMDChangelogEntry{Version: "1.0.0", Change: "ok"}, "changelog entry date is missing"},
		{"entry date bad format", spec.SkillMDChangelogEntry{Version: "1.0.0", Date: "12.06.2026", Change: "ok"}, "YYYY-MM-DD"},
		{"missing entry change", spec.SkillMDChangelogEntry{Version: "1.0.0", Date: "2026-06-12"}, "changelog entry change is missing"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fm := validFrontmatter()
			fm.Changelog = []spec.SkillMDChangelogEntry{tc.entry}
			fm.Version = tc.entry.Version
			errs := spec.ValidateSkillMDFrontmatter(fm)
			found := false
			for _, e := range errs {
				if strings.Contains(e, tc.errStr) {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("expected error containing %q, got: %v", tc.errStr, errs)
			}
		})
	}
}

func TestValidateSkillMDFrontmatter_LastModifiedOlderThanChangelog(t *testing.T) {
	fm := validFrontmatter()
	fm.LastModified = "2020-01-01"
	fm.Changelog[0].Date = "2026-06-12"
	errs := spec.ValidateSkillMDFrontmatter(fm)
	found := false
	for _, e := range errs {
		if strings.Contains(e, "last_modified is older than newest changelog entry") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected last_modified older error, got: %v", errs)
	}
}
