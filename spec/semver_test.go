package spec_test

import (
	"testing"

	"github.com/domehahn/sklib/spec"
)

func TestNormalizeVersion(t *testing.T) {
	cases := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{"v1.2.3", "1.2.3", false},
		{"1.2.3", "1.2.3", false},
		{"0.0.1", "0.0.1", false},
		{"1.0.0-alpha", "1.0.0-alpha", false},
		{"1.0.0+build.123", "1.0.0+build.123", false},
		{"1.0.0-beta+exp.sha.5114f85", "1.0.0-beta+exp.sha.5114f85", false},
		{"1.2", "", true},
		{"latest", "", true},
		{"", "", true},
		{"v", "", true},
		{"1.2.3.4", "", true},
		{"01.2.3", "", true},
	}
	for _, tc := range cases {
		got, err := spec.NormalizeVersion(tc.in)
		if (err != nil) != tc.wantErr {
			t.Errorf("NormalizeVersion(%q) error = %v, wantErr = %v", tc.in, err, tc.wantErr)
			continue
		}
		if !tc.wantErr && got != tc.want {
			t.Errorf("NormalizeVersion(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestIsStableSemVer(t *testing.T) {
	stable := []string{"1.2.3", "v1.2.3", "0.0.0", "10.20.30"}
	for _, v := range stable {
		if !spec.IsStableSemVer(v) {
			t.Errorf("IsStableSemVer(%q) = false, want true", v)
		}
	}
	notStable := []string{"1.2.3-alpha", "1.2.3+build", "1.2", "latest", ""}
	for _, v := range notStable {
		if spec.IsStableSemVer(v) {
			t.Errorf("IsStableSemVer(%q) = true, want false", v)
		}
	}
}

func TestIsSemVer(t *testing.T) {
	valid := []string{"1.2.3", "v1.2.3", "1.0.0-alpha", "1.0.0+001", "1.0.0-beta+exp"}
	for _, v := range valid {
		if !spec.IsSemVer(v) {
			t.Errorf("IsSemVer(%q) = false, want true", v)
		}
	}
	invalid := []string{"1.2", "latest", "", "1.2.3.4"}
	for _, v := range invalid {
		if spec.IsSemVer(v) {
			t.Errorf("IsSemVer(%q) = true, want false", v)
		}
	}
}

func TestCompareVersions(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"1.0.0", "1.0.0", 0},
		{"1.0.0", "2.0.0", -1},
		{"2.0.0", "1.0.0", 1},
		{"1.1.0", "1.0.9", 1},
		{"1.0.1", "1.0.2", -1},
		{"10.0.0", "9.9.9", 1},
	}
	for _, tc := range cases {
		got := spec.CompareVersions(tc.a, tc.b)
		if got != tc.want {
			t.Errorf("CompareVersions(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestCompareVersionsSafe(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"1.0.0", "1.0.0", 0},
		{"1.0.0", "2.0.0", -1},
		{"2.0.0", "1.0.0", 1},
		{"1.2.3", "1.2.4", -1},
		{"1.0.0-alpha", "1.0.0-alpha", 0},
	}
	for _, tc := range cases {
		got, err := spec.CompareVersionsSafe(tc.a, tc.b)
		if err != nil {
			t.Errorf("CompareVersionsSafe(%q, %q) unexpected error: %v", tc.a, tc.b, err)
			continue
		}
		if got != tc.want {
			t.Errorf("CompareVersionsSafe(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}

	if _, err := spec.CompareVersionsSafe("not-semver", "1.0.0"); err == nil {
		t.Error("expected error for invalid semver in CompareVersionsSafe")
	}
	if _, err := spec.CompareVersionsSafe("1.0.0", "also-bad"); err == nil {
		t.Error("expected error for invalid second arg in CompareVersionsSafe")
	}
}

func TestCompareVersions_Panic(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("expected CompareVersions to panic for invalid semver input")
		}
	}()
	spec.CompareVersions("not-a-semver", "1.0.0")
}

// SemVer 2.0.0 section 11 example, in ascending precedence, plus build metadata (ignored) and numeric identifiers longer than an int.
func TestCompareVersionsSafePrecedence(t *testing.T) {
	ordered := []string{"1.0.0-alpha", "1.0.0-alpha.1", "1.0.0-alpha.beta", "1.0.0-beta", "1.0.0-beta.2", "1.0.0-beta.11",
		"1.0.0-rc.1", "1.0.0", "1.0.1-0", "1.0.1-99999999999999999999", "1.0.1-a", "1.0.1", "2.0.0"}
	for i := range ordered {
		for j := range ordered {
			got, err := spec.CompareVersionsSafe(ordered[i], ordered[j])
			if err != nil {
				t.Fatalf("CompareVersionsSafe(%q, %q): %v", ordered[i], ordered[j], err)
			}
			want := 0
			if i < j {
				want = -1
			} else if i > j {
				want = 1
			}
			if got != want {
				t.Errorf("CompareVersionsSafe(%q, %q) = %d, want %d", ordered[i], ordered[j], got, want)
			}
		}
	}
	if c, _ := spec.CompareVersionsSafe("1.0.0+a", "1.0.0+b"); c != 0 {
		t.Errorf("build metadata must not affect precedence, got %d", c)
	}
	// Regression: a pre-release used to compare equal to its release, so "latest" could resolve to it.
	if c, _ := spec.CompareVersionsSafe("1.0.0-rc.1", "1.0.0"); c != -1 {
		t.Errorf("1.0.0-rc.1 must rank below 1.0.0, got %d", c)
	}
}

func TestMalformedPreReleaseAndBuildAreNotSemVer(t *testing.T) {
	for _, v := range []string{"1.0.0-", "1.0.0+", "1.0.0-rc..1", "1.0.0-01", "1.0.0-rc.01", "1.0.0-rc_1", "1.0.0+b..1", "1.0.0+b_1",
		"1.0.0-ü", "1.+2.3", "1.2.+3"} {
		if spec.IsSemVer(v) {
			t.Errorf("IsSemVer(%q) = true, want false", v)
		}
		if spec.IsPreRelease(v) {
			t.Errorf("IsPreRelease(%q) = true, want false", v)
		}
	}
	for _, v := range []string{"1.0.0-0", "1.0.0-x-y-z.--", "1.0.0-0a", "1.0.0+001", "1.0.0-rc.1+build.01"} {
		if !spec.IsSemVer(v) {
			t.Errorf("IsSemVer(%q) = false, want true", v)
		}
	}
	if !spec.IsPreRelease("1.0.0-rc.1") || spec.IsPreRelease("1.0.0") || spec.IsPreRelease("1.0.0+b") {
		t.Error("IsPreRelease must be true only for a valid version with a pre-release part")
	}
}
