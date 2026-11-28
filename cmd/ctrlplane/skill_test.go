package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Each command the skill shows is a command of this CLI, and install puts the skill where Claude
// Code looks for it.
func TestSkill(t *testing.T) {
	for line := range strings.SplitSeq(string(skill), "\n") {
		if f := strings.Fields(line); len(f) > 1 && f[0] == "ctrlplane" {
			if _, _, err := root().Find(f[1:2]); err != nil {
				t.Errorf("%q: %v", line, err)
			}
		}
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	if err := installSkill(""); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(filepath.Join(home, ".claude", "skills", "ctrlplane", "SKILL.md")); err != nil || !bytes.Equal(b, skill) {
		t.Fatalf("installed skill: %v", err)
	}
}
