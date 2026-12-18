package spec_test

import (
	"strings"
	"testing"

	"github.com/domehahn/sklib/spec"
)

// goldenTreeDigest is the cross-repo tree digest vector (skillspec vectors/tree-digest.json golden_digest).
const goldenTreeDigest = "sha256:0dc5d8a2fb332ca98a49a9d5ec09d1bf0c87a6e85a9c9ebac74e35ffdb6f45c8"

func TestValidateTreeDigest_Valid(t *testing.T) {
	for _, v := range []string{goldenTreeDigest, "sha256:" + strings.Repeat("0", 64), "sha256:" + strings.Repeat("f", 64)} {
		if err := spec.ValidateTreeDigest(v); err != nil {
			t.Errorf("%q: unexpected error: %v", v, err)
		}
	}
}

func TestValidateTreeDigest_Invalid(t *testing.T) {
	hex := strings.TrimPrefix(goldenTreeDigest, "sha256:")
	cases := map[string]string{
		"empty":            "",
		"bare hex":         hex,
		"uppercase hex":    "sha256:" + strings.ToUpper(hex),
		"uppercase prefix": "SHA256:" + hex,
		"other algorithm":  "sha512:" + hex,
		"short":            goldenTreeDigest[:len(goldenTreeDigest)-1],
		"long":             goldenTreeDigest + "0",
		"non-hex":          "sha256:" + strings.Repeat("g", 64),
		"leading space":    " " + goldenTreeDigest,
		"trailing newline": goldenTreeDigest + "\n",
		"prefix only":      "sha256:",
		"multibyte":        "sha256:" + strings.Repeat("é", 32),
	}
	for name, v := range cases {
		if err := spec.ValidateTreeDigest(v); err == nil {
			t.Errorf("%s (%q): expected an error", name, v)
		}
	}
}

func lockEntry(treeDigest string) spec.LockedSkill {
	return spec.LockedSkill{Name: "my-skill", Version: "1.0.0", Source: "reg", SHA256: validSHA256, TreeDigest: treeDigest}
}

func TestValidateLockBasic_TreeDigestOptionalInV1(t *testing.T) {
	for _, v := range []int{0, spec.LockVersion1} {
		if err := spec.ValidateLockBasic(spec.AgentSkillsLock{Version: v, Skills: []spec.LockedSkill{lockEntry("")}}); err != nil {
			t.Errorf("version %d without tree_digest: %v", v, err)
		}
		if err := spec.ValidateLockBasic(spec.AgentSkillsLock{Version: v, Skills: []spec.LockedSkill{lockEntry(goldenTreeDigest)}}); err != nil {
			t.Errorf("version %d with tree_digest: %v", v, err)
		}
	}
}

func TestValidateLockBasic_InvalidTreeDigestRefusedInEveryVersion(t *testing.T) {
	for _, v := range []int{0, spec.LockVersion1, spec.LockVersion2} {
		err := spec.ValidateLockBasic(spec.AgentSkillsLock{Version: v, Skills: []spec.LockedSkill{lockEntry(strings.ToUpper(goldenTreeDigest))}})
		if err == nil || !strings.Contains(err.Error(), "tree_digest") {
			t.Errorf("version %d: expected a tree_digest error, got %v", v, err)
		}
	}
}

func TestValidateLockBasic_V2RequiresTreeDigestInEveryEntry(t *testing.T) {
	ok := spec.AgentSkillsLock{Version: spec.LockVersion2, Skills: []spec.LockedSkill{lockEntry(goldenTreeDigest)}}
	if err := spec.ValidateLockBasic(ok); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	missing := spec.AgentSkillsLock{Version: spec.LockVersion2, Skills: []spec.LockedSkill{lockEntry(goldenTreeDigest), lockEntry("")}}
	missing.Skills[1].Name = "other"
	err := spec.ValidateLockBasic(missing)
	if err == nil || !strings.Contains(err.Error(), "skills[1]") || !strings.Contains(err.Error(), "tree_digest") {
		t.Errorf("expected skills[1] tree_digest error, got %v", err)
	}
}

func TestValidateLockBasic_UnknownVersionRefused(t *testing.T) {
	for _, v := range []int{-1, 3, 99} {
		if err := spec.ValidateLockBasic(spec.AgentSkillsLock{Version: v, Skills: []spec.LockedSkill{lockEntry(goldenTreeDigest)}}); err == nil {
			t.Errorf("version %d: expected an error", v)
		}
	}
}

func TestLockVersionConstants(t *testing.T) {
	if spec.LockVersion1 != 1 || spec.LockVersion2 != 2 || !spec.IsKnownLockVersion(1) || !spec.IsKnownLockVersion(2) || spec.IsKnownLockVersion(3) {
		t.Error("lock version constants do not match the skillspec schema enum [1, 2]")
	}
}
