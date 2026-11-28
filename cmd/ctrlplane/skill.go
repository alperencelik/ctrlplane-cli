package main

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

// The agent skill: SKILL.md teaches Claude Code (and other agents that read Agent Skills) to use
// this CLI. It ships inside the binary, so it matches the installed version.

//go:embed SKILL.md
var skill []byte

func skillCmd() *cobra.Command {
	c := &cobra.Command{Use: "skill", Short: "Print the agent skill for this CLI, or install it for Claude Code",
		Example: `  ctrlplane skill                                 # print it
  ctrlplane skill install                         # ~/.claude/skills/ctrlplane/SKILL.md
  ctrlplane skill install --dir .claude/skills    # this project only, or another agent's skills directory`,
		Args: cobra.NoArgs, RunE: func(*cobra.Command, []string) error { _, err := os.Stdout.Write(skill); return err }}
	dir := ""
	install := &cobra.Command{Use: "install", Short: "Install the skill for Claude Code (or, with --dir, another agent); again to update it", Args: cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error { return installSkill(dir) }}
	install.Flags().StringVar(&dir, "dir", "", "the agent's skills directory (default ~/.claude/skills)")
	c.AddCommand(install)
	return c
}

func installSkill(dir string) error {
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		dir = filepath.Join(home, ".claude", "skills")
	}
	p := filepath.Join(dir, "ctrlplane", "SKILL.md")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(p, skill, 0o644); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "Installed the skill at %s. Your agent loads it in its next session.\n", p)
	return nil
}
