package main

import (
	"encoding/json"
	"os"
	"regexp"
	"testing"
)

// Every plugin manifest names the CLI's version.
func TestVersionMatchesPlugins(t *testing.T) {
	for _, path := range []string{".claude-plugin/plugin.json", ".codex-plugin/plugin.json", ".claude-plugin/marketplace.json"} {
		data, err := os.ReadFile("../../" + path)
		if err != nil {
			t.Fatal(err)
		}
		var m struct {
			Version string
			Plugins []struct{ Version string }
		}
		if err := json.Unmarshal(data, &m); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		versions := []string{m.Version}
		if m.Plugins != nil {
			versions = nil
			for _, p := range m.Plugins {
				versions = append(versions, p.Version)
			}
		}
		for _, v := range versions {
			if v != version {
				t.Errorf("%s: version %q, CLI version %q", path, v, version)
			}
		}
	}

	const amp = "amp/zettelkasten/index.ts"
	data, err := os.ReadFile("../../" + amp)
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?m)^const VERSION = "([^"]+)"`).FindSubmatch(data)
	if m == nil {
		t.Fatalf("%s: no const VERSION line", amp)
	}
	if string(m[1]) != version {
		t.Errorf("%s: version %q, CLI version %q", amp, m[1], version)
	}
}
