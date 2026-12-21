package release_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

const (
	mygoPath      = "../../mygo.json"
	packagePath   = "../../package.json"
	changelogPath = "../../CHANGELOG.md"
)

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(b)
}

type mygoConfig struct {
	Version string `json:"version"`
	Updates struct {
		PublicKey string `json:"publicKey"`
		GitHub    string `json:"github"`
		TagPrefix string `json:"tagPrefix"`
	} `json:"updates"`
}

func readMygoConfig(t *testing.T) mygoConfig {
	t.Helper()
	var cfg mygoConfig
	if err := json.Unmarshal([]byte(readFile(t, mygoPath)), &cfg); err != nil {
		t.Fatalf("parse mygo.json: %v", err)
	}
	return cfg
}

// GoNotes is packaged locally. Its executable must not update itself to Muse.
func TestLocalBuildHasNoUpdateFeed(t *testing.T) {
	cfg := readMygoConfig(t)
	if cfg.Updates.PublicKey != "" || cfg.Updates.GitHub != "" || cfg.Updates.TagPrefix != "" {
		t.Fatal("GoNotes has no configured release feed")
	}
}

// TestReleaseNotesCoverTheCurrentVersion runs mygo's ReleaseNotes rule over
// the changelog: `mygo build -upload` fails when the current version's
// section is empty, and a "## " subheading would end it early.
func TestReleaseNotesCoverTheCurrentVersion(t *testing.T) {
	cfg := readMygoConfig(t)
	notes := releaseNotes(readFile(t, changelogPath), cfg.Version)
	if notes == "" {
		t.Fatalf("CHANGELOG.md has no notes for %s; mygo build -upload fails on an empty section", cfg.Version)
	}
	for _, line := range strings.Split(notes, "\n") {
		if strings.HasPrefix(line, "## ") {
			t.Fatalf("the %s section contains a level-2 heading %q; mygo stops the notes there", cfg.Version, line)
		}
	}
	for _, want := range []string{"自动更新", "手动安装"} {
		if !strings.Contains(notes, want) {
			t.Fatalf("the %s release notes do not mention %q", cfg.Version, want)
		}
	}
}

// TestVersionIsBumpedForThisRelease: the manifest, package.json and changelog
// must agree on the version the tag will carry.
func TestVersionIsBumpedForThisRelease(t *testing.T) {
	cfg := readMygoConfig(t)
	if cfg.Version == "" {
		t.Fatal("missing mygo.json version")
	}
	var pkg struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal([]byte(readFile(t, packagePath)), &pkg); err != nil {
		t.Fatalf("parse package.json: %v", err)
	}
	if pkg.Version != cfg.Version {
		t.Fatalf("package.json version = %q, want %q", pkg.Version, cfg.Version)
	}
	if !strings.Contains(readFile(t, changelogPath), "## "+cfg.Version) {
		t.Fatalf("CHANGELOG.md has no ## %s section", cfg.Version)
	}
}

// releaseNotes mirrors mygo's internal/update.ReleaseNotes: the text under
// the "## <version>" heading, up to the next "## " heading.
func releaseNotes(changelog, version string) string {
	var notes []string
	in := false
	version = strings.TrimPrefix(version, "v")
	for _, line := range strings.Split(strings.ReplaceAll(changelog, "\r\n", "\n"), "\n") {
		if rest, ok := strings.CutPrefix(line, "## "); ok {
			if in {
				break
			}
			fields := strings.Fields(rest)
			in = len(fields) > 0 && strings.TrimPrefix(headingVersion(fields[0]), "v") == version
			continue
		}
		if in {
			notes = append(notes, line)
		}
	}
	return strings.TrimSpace(strings.Join(notes, "\n"))
}

func headingVersion(s string) string {
	if rest, ok := strings.CutPrefix(s, "["); ok {
		s, _, _ = strings.Cut(rest, "]")
	}
	return s
}
