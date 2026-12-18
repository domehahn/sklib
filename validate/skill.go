package validate

import (
	"regexp"
	"strings"

	"github.com/domehahn/sklib/spec"
)

// sourceCommitRe allows 40-char (SHA-1) or 64-char (SHA-256) lowercase hex.
var sourceCommitRe = regexp.MustCompile(`^[0-9a-f]{40}([0-9a-f]{24})?$`)

// ValidateSkillMetadata validates the metadata fields of a Skill struct.
// In strict mode, description, compatible_with, and entrypoint are required.
func ValidateSkillMetadata(s spec.Skill, opts Options) Result {
	var r Result

	if err := spec.ValidateSkillName(s.Name); err != nil {
		r.AddError("name", err.Error())
	}
	if s.Namespace != "" {
		if err := spec.ValidateNamespace(s.Namespace); err != nil {
			r.AddError("namespace", err.Error())
		}
	}
	if s.Version == "" {
		r.AddError("version", "version must not be empty")
	} else if !spec.IsSemVer(s.Version) {
		r.AddError("version", "version must be valid SemVer: "+s.Version)
	}

	if opts.Strict {
		if s.Description == "" {
			r.AddError("description", "description must not be empty (strict mode)")
		}
		if len(s.CompatibleWith) == 0 {
			r.AddError("compatible_with", "compatible_with must not be empty (strict mode)")
		}
		if s.Entrypoint == "" {
			r.AddError("entrypoint", "entrypoint must not be empty (strict mode)")
		}
	} else {
		if s.Description == "" {
			r.AddWarning("description", "description is empty")
		}
		if len(s.CompatibleWith) == 0 {
			r.AddWarning("compatible_with", "compatible_with is empty")
		}
		if s.Entrypoint == "" {
			r.AddWarning("entrypoint", "entrypoint is empty; defaulting to SKILL.md")
		}
	}

	// compatible_with: known platform enum + uniqueItems
	seenPlatforms := make(map[spec.Platform]bool)
	for i, p := range s.CompatibleWith {
		if !spec.IsKnownPlatform(string(p)) {
			r.AddErrorCode("compatible_with", "unknown_platform",
				"compatible_with["+itoa(i)+"]: unknown platform "+string(p))
		}
		if seenPlatforms[p] {
			r.AddErrorCode("compatible_with", "duplicate_platform",
				"compatible_with["+itoa(i)+"]: duplicate platform "+string(p))
		}
		seenPlatforms[p] = true
	}

	// entrypoint: must be a safe relative path when non-empty
	if s.Entrypoint != "" && !isValidRelativePath(s.Entrypoint) {
		r.AddError("entrypoint", "entrypoint must be a safe relative path (no absolute paths or .. traversal): "+s.Entrypoint)
	}

	// owners: non-empty items + uniqueItems
	seenOwners := make(map[string]bool)
	for i, o := range s.Owners {
		if o == "" {
			r.AddError("owners", "owners["+itoa(i)+"]: owner must not be empty")
			continue
		}
		if seenOwners[o] {
			r.AddErrorCode("owners", "duplicate_owner", "owners["+itoa(i)+"]: duplicate owner "+o)
		}
		seenOwners[o] = true
	}

	// tags: non-empty items + uniqueItems
	seenTags := make(map[string]bool)
	for i, tag := range s.Tags {
		if tag == "" {
			r.AddError("tags", "tags["+itoa(i)+"]: tag must not be empty")
			continue
		}
		if seenTags[tag] {
			r.AddErrorCode("tags", "duplicate_tag", "tags["+itoa(i)+"]: duplicate tag "+tag)
		}
		seenTags[tag] = true
	}

	if s.License != "" {
		for _, c := range s.License {
			if c < 0x20 || c == 0x7F {
				r.AddError("license", "license contains invalid control characters")
				break
			}
		}
	}

	r.Finalize()
	return r
}

// ValidateManifestSkill validates a single ManifestSkill entry.
func ValidateManifestSkill(s spec.ManifestSkill, opts Options) Result {
	var r Result

	if s.Name == "" {
		r.AddError("name", "name must not be empty")
	} else if err := spec.ValidateSkillName(s.Name); err != nil {
		r.AddError("name", err.Error())
	}
	if s.Namespace != "" {
		if err := spec.ValidateNamespace(s.Namespace); err != nil {
			r.AddError("namespace", err.Error())
		}
	}
	// version accepts constraint expressions (^1.5, >=1.0 <2.0, latest) — any string is valid per schema.

	// platforms: known enum + uniqueItems
	seenManifestPlatforms := make(map[spec.Platform]bool)
	for i, p := range s.Platforms {
		if !spec.IsKnownPlatform(string(p)) {
			r.AddErrorCode("platforms", "unknown_platform",
				"platforms["+itoa(i)+"]: unknown platform "+string(p))
		}
		if seenManifestPlatforms[p] {
			r.AddErrorCode("platforms", "duplicate_platform",
				"platforms["+itoa(i)+"]: duplicate platform "+string(p))
		}
		seenManifestPlatforms[p] = true
	}

	// Schema note: both source and path may be present for fallback — this is a warning, not an error.
	if s.Source != "" && s.Path != "" {
		r.AddWarning("source", "source and path are both set; path takes precedence for local development")
	}

	r.Finalize()
	return r
}

// ValidateLockEntry validates a single LockedSkill entry.
func ValidateLockEntry(s spec.LockedSkill, opts Options) Result {
	var r Result

	if s.Name == "" {
		r.AddError("name", "name must not be empty")
	} else if err := spec.ValidateSkillName(s.Name); err != nil {
		r.AddError("name", err.Error())
	}
	if s.Namespace != "" {
		if err := spec.ValidateNamespace(s.Namespace); err != nil {
			r.AddError("namespace", err.Error())
		}
	}
	if s.Version == "" {
		r.AddError("version", "version must not be empty")
	} else if !spec.IsSemVer(s.Version) {
		r.AddError("version", "locked version must be exact SemVer (no ranges or 'latest'): "+s.Version)
	}
	if s.Source == "" {
		r.AddError("source", "source must not be empty")
	}
	if err := spec.ValidateSHA256(s.SHA256); err != nil {
		r.AddError("sha256", err.Error())
	}
	if s.TreeDigest != "" {
		if err := spec.ValidateTreeDigest(s.TreeDigest); err != nil {
			r.AddErrorCode("tree_digest", "invalid_tree_digest", err.Error())
		}
	}

	if s.RegistryType != "" && !spec.IsKnownRegistryType(s.RegistryType) {
		r.AddErrorCode("registry_type", "unknown_registry_type",
			"unknown registry_type: "+s.RegistryType)
	}
	if s.PackageType != "" && !spec.IsKnownPackageType(s.PackageType) {
		r.AddErrorCode("package_type", "unknown_package_type",
			"unknown package_type: "+s.PackageType)
	}
	if s.SourceCommit != "" && !sourceCommitRe.MatchString(s.SourceCommit) {
		r.AddError("source_commit", "source_commit must be a 40- or 64-character lowercase hex string")
	}
	if s.DownloadURL != "" && !isHTTPURL(s.DownloadURL) {
		r.AddError("download_url", "download_url must start with http:// or https://")
	}
	if s.RegistryURL != "" && !isHTTPURL(s.RegistryURL) {
		r.AddError("registry_url", "registry_url must start with http:// or https://")
	}

	// compatible_with: known platform enum + uniqueItems
	seenLockPlatforms := make(map[spec.Platform]bool)
	for i, p := range s.CompatibleWith {
		if !spec.IsKnownPlatform(string(p)) {
			r.AddErrorCode("compatible_with", "unknown_platform",
				"compatible_with["+itoa(i)+"]: unknown platform "+string(p))
		}
		if seenLockPlatforms[p] {
			r.AddErrorCode("compatible_with", "duplicate_platform",
				"compatible_with["+itoa(i)+"]: duplicate platform "+string(p))
		}
		seenLockPlatforms[p] = true
	}

	// installed_to: minLength 1 per item + uniqueItems
	seenPaths := make(map[string]bool)
	for i, path := range s.InstalledTo {
		if path == "" {
			r.AddError("installed_to", "installed_to["+itoa(i)+"]: install path must not be empty")
			continue
		}
		if seenPaths[path] {
			r.AddErrorCode("installed_to", "duplicate_path",
				"installed_to["+itoa(i)+"]: duplicate install path "+path)
		}
		seenPaths[path] = true
	}

	r.Finalize()
	return r
}

// ValidateRegistryConfig validates a single registry entry from AgentSkillsManifest.
// alias is used in error messages; pass "" if there is no alias.
func ValidateRegistryConfig(alias string, reg spec.RegistryConfig, opts Options) Result {
	var r Result

	pfx := func(msg string) string {
		if alias != "" {
			return "registry " + alias + ": " + msg
		}
		return msg
	}

	if reg.Type == "" {
		r.AddError("type", pfx("registry type must not be empty"))
	} else if !spec.IsKnownRegistryType(reg.Type) {
		r.AddErrorCode("type", "unknown_registry_type", pfx("unknown registry type: "+reg.Type))
	}

	if strings.EqualFold(reg.Type, "local") {
		if reg.Path == "" {
			r.AddError("path", pfx("local registry requires path to be set"))
		}
	} else if reg.Type != "" {
		// Non-local registries require a URL.
		if reg.URL == "" {
			r.AddError("url", pfx("non-local registry requires url to be set"))
		} else if !isHTTPURL(reg.URL) {
			r.AddError("url", pfx("registry URL must start with http:// or https://"))
		}
	}

	// Detect credentials set without a type (schema requires type when auth is used).
	authCredentialsSet := reg.Auth.Token != "" || reg.Auth.TokenEnv != "" ||
		reg.Auth.Username != "" || reg.Auth.UsernameEnv != "" ||
		reg.Auth.Password != "" || reg.Auth.PasswordEnv != "" ||
		reg.Auth.HeaderName != ""
	if authCredentialsSet && reg.Auth.Type == "" {
		r.AddError("auth.type", pfx("auth type must be set when auth credentials are configured"))
	}

	if reg.Auth.Type != "" {
		// Inline credential values are not allowed: schema only defines _env fields.
		// Credentials must be stored in environment variables, not in config files.
		if reg.Auth.Token != "" {
			r.AddError("auth.token", pfx("inline credentials not allowed; use token_env instead"))
		}
		if reg.Auth.Username != "" {
			r.AddError("auth.username", pfx("inline credentials not allowed; use username_env instead"))
		}
		if reg.Auth.Password != "" {
			r.AddError("auth.password", pfx("inline credentials not allowed; use password_env instead"))
		}

		switch strings.ToLower(reg.Auth.Type) {
		case "bearer":
			if reg.Auth.TokenEnv == "" {
				r.AddError("auth.token_env", pfx("bearer auth requires token_env"))
			}
		case "basic":
			if reg.Auth.UsernameEnv == "" {
				r.AddError("auth.username_env", pfx("basic auth requires username_env"))
			}
			if reg.Auth.PasswordEnv == "" {
				r.AddError("auth.password_env", pfx("basic auth requires password_env"))
			}
		case "header":
			if reg.Auth.HeaderName == "" {
				r.AddError("auth.header_name", pfx("header auth requires header_name"))
			}
			if reg.Auth.TokenEnv == "" {
				r.AddError("auth.token_env", pfx("header auth requires token_env"))
			}
		case "none":
			// explicitly no auth — valid
		default:
			r.AddErrorCode("auth.type", "unknown_auth_type", pfx("unknown auth type: "+reg.Auth.Type))
		}
	}

	r.Finalize()
	return r
}

// isValidRelativePath returns true if p is a safe relative path: no absolute prefix,
// no ".." component, no backslash-based traversal.
func isValidRelativePath(p string) bool {
	if strings.HasPrefix(p, "/") || strings.HasPrefix(p, "\\") {
		return false
	}
	for _, part := range strings.FieldsFunc(p, func(r rune) bool { return r == '/' || r == '\\' }) {
		if part == ".." {
			return false
		}
	}
	return true
}

func isHTTPURL(s string) bool {
	return strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://")
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	buf := [20]byte{}
	pos := len(buf)
	for n > 0 {
		pos--
		buf[pos] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[pos:])
}
