package spec

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
)

// Vendored byte-for-byte from skillspec vectors/prerelease-admission.json (contract version 1); the digest pins the copy.
const prereleaseVectorsSHA256 = "19135744d4233393456f0dfa556ec0bfcb340476d33357092a9eadef9f0b00ce"

func TestSkillspecPrereleaseVectors(t *testing.T) {
	raw, err := os.ReadFile("testdata/skillspec-prerelease-admission.json")
	if err != nil {
		t.Fatal(err)
	}
	if sum := sha256.Sum256(raw); hex.EncodeToString(sum[:]) != prereleaseVectorsSHA256 {
		t.Fatal("vendored vectors changed without updating the pinned digest")
	}
	var doc struct {
		ProductionNames []string `json:"production_names"`
		Vectors         []struct {
			Name                 string   `json:"name"`
			Version              *string  `json:"version"`
			Environment          string   `json:"environment"`
			Authorized           []string `json:"authorized"`
			ProductionMode       bool     `json:"production_mode"`
			SignedVersion        *string  `json:"signed_version"`
			RequireSignedVersion bool     `json:"require_signed_version"`
			Expect               string   `json:"expect"`
		} `json:"vectors"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.ProductionNames) != len(ProductionEnvironmentNames) {
		t.Fatalf("production names differ: %v", doc.ProductionNames)
	}
	for _, n := range doc.ProductionNames {
		if !IsProductionEnvironment(n) {
			t.Fatalf("%q is production in the contract", n)
		}
	}
	for _, v := range doc.Vectors {
		t.Run(v.Name, func(t *testing.T) {
			a := VersionAdmission{Environment: v.Environment, Authorized: v.Authorized, ProductionMode: v.ProductionMode,
				RequireSignedVersion: v.RequireSignedVersion}
			if v.Version != nil {
				a.Version = *v.Version
			}
			if v.SignedVersion != nil {
				a.SignedVersion = *v.SignedVersion
			}
			if got := a.Decide(); got != v.Expect {
				t.Fatalf("got %s, want %s", got, v.Expect)
			}
		})
	}
}

func TestIsSkillVersionIsStricterThanIsSemVer(t *testing.T) {
	for _, v := range []string{"v1.2.3", "1.2.3+b", "1.2.3-rc.1+b"} {
		if !IsSemVer(v) || IsSkillVersion(v) {
			t.Fatalf("%s: IsSemVer %v, IsSkillVersion %v", v, IsSemVer(v), IsSkillVersion(v))
		}
	}
}
