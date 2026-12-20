package validate

import (
	"fmt"
	"regexp"

	"github.com/domehahn/sklib/packageio"
	"github.com/domehahn/sklib/spec"
)

// packageSourceCommitRe matches exactly a 40-character lowercase hex SHA-1.
var packageSourceCommitRe = regexp.MustCompile(`^[0-9a-f]{40}$`)

// ValidateSkillFiles checks that all required package files are present and no forbidden paths exist.
func ValidateSkillFiles(paths []string, opts Options) Result {
	var r Result

	if err := packageio.ValidatePackageLayout(paths); err != nil {
		r.AddError("layout", err.Error())
	}

	fsResult := ValidatePackageLayout(paths)
	r.Findings = append(r.Findings, fsResult.Findings...)

	r.Finalize()
	return r
}

// ValidatePackageManifest validates a PackageManifest for required fields and enum values.
func ValidatePackageManifest(m spec.PackageManifest, opts Options) Result {
	var r Result

	// spec_version must be 1; 0 (unset) produces a warning since NormalizeManifestDefaults fills it in
	switch m.SpecVersion {
	case 1:
		// valid
	case 0:
		r.AddWarning("spec_version", "spec_version is unset; expected 1")
	default:
		r.AddErrorCode("spec_version", "invalid_spec_version",
			fmt.Sprintf("spec_version must be 1, got %d", m.SpecVersion))
	}

	if err := spec.ValidateSkillName(m.Name); err != nil {
		r.AddError("name", err.Error())
	}

	// namespace is required by the schema
	if m.Namespace == "" {
		r.AddError("namespace", "namespace must not be empty")
	} else if err := spec.ValidateNamespace(m.Namespace); err != nil {
		r.AddError("namespace", err.Error())
	}

	if m.Version == "" {
		r.AddError("version", "version must not be empty")
	} else if !spec.IsSemVer(m.Version) {
		r.AddError("version", "package version must be valid SemVer: "+m.Version)
	}

	// entrypoint is optional per schema; warn when absent so packagers notice
	if m.Entrypoint == "" {
		r.AddWarning("entrypoint", "entrypoint is not set")
	}

	// package_type: required and must be a known value
	if m.PackageType == "" {
		r.AddError("package_type", "package_type must not be empty")
	} else if !spec.IsKnownPackageType(m.PackageType) {
		r.AddErrorCode("package_type", "unknown_package_type", "unknown package_type: "+m.PackageType)
	}

	// sha256 is optional (skillspec package-manifest.schema.json): manifest.json is inside the archive and cannot carry the digest of that
	// archive; the package digest lives in the registry and the lockfile. When present it must still be well-formed.
	if m.SHA256 != "" {
		if err := spec.ValidateSHA256(m.SHA256); err != nil {
			r.AddError("sha256", err.Error())
		}
	}

	// files: required, minItems 1, items minLength 1, uniqueItems
	if len(m.Files) == 0 {
		r.AddError("files", "files must not be empty")
	} else {
		seenFiles := make(map[string]bool, len(m.Files))
		for i, f := range m.Files {
			if f == "" {
				r.AddError("files", "files["+itoa(i)+"]: file path must not be empty")
				continue
			}
			if seenFiles[f] {
				r.AddErrorCode("files", "duplicate_file",
					"files["+itoa(i)+"]: duplicate file path "+f)
			}
			seenFiles[f] = true
		}
	}

	// source_commit: exactly 40-char lowercase hex when present
	if m.SourceCommit != "" && !packageSourceCommitRe.MatchString(m.SourceCommit) {
		r.AddError("source_commit", "source_commit must be a 40-character lowercase hex SHA: "+m.SourceCommit)
	}

	// compatible_with: known platform enum + uniqueItems
	seenPkgPlatforms := make(map[spec.Platform]bool)
	for i, p := range m.CompatibleWith {
		if !spec.IsKnownPlatform(string(p)) {
			r.AddErrorCode("compatible_with", "unknown_platform",
				"compatible_with["+itoa(i)+"]: unknown platform "+string(p))
		}
		if seenPkgPlatforms[p] {
			r.AddErrorCode("compatible_with", "duplicate_platform",
				"compatible_with["+itoa(i)+"]: duplicate platform "+string(p))
		}
		seenPkgPlatforms[p] = true
	}

	r.Finalize()
	return r
}
