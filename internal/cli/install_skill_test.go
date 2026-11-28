package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunInstallSkillsWritesCodexSkillDirectory(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	if err := runInstallSkills([]string{"backlog"}, false, false, true); err != nil {
		t.Fatalf("runInstallSkills: %v", err)
	}

	dest := filepath.Join(home, ".codex", "skills", "backlog", "SKILL.md")
	body, err := os.ReadFile(dest)
	if err != nil {
		t.Fatalf("read Codex skill: %v", err)
	}

	got := string(body)
	for _, want := range []string{
		"---\nname: backlog\n",
		// The wording of the description is free to change; the frontmatter key is not.
		"\ndescription: ",
		"You have access to the `backlog` CLI.",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("Codex skill body missing %q", want)
		}
	}

	oldPromptPath := filepath.Join(home, ".codex", "prompts", "backlog.md")
	if _, err := os.Stat(oldPromptPath); !os.IsNotExist(err) {
		t.Fatalf("old Codex prompt path exists or stat failed unexpectedly: %v", err)
	}
}

func TestRunInstallSkillsWritesReferenceFiles(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	if err := runInstallSkills([]string{"backlog-loop"}, false, false, true); err != nil {
		t.Fatalf("runInstallSkills: %v", err)
	}

	for _, tool := range []string{".claude", ".codex"} {
		dest := filepath.Join(home, tool, "skills", "backlog-loop", "judge-mall.md")
		body, err := os.ReadFile(dest)
		if err != nil {
			t.Fatalf("read reference file for %s: %v", tool, err)
		}
		if !strings.Contains(string(body), "[JUDGE RECEIPT]") {
			t.Fatalf("judge-mall.md for %s lacks the receipt format", tool)
		}
		mallar := filepath.Join(home, tool, "skills", "backlog-loop", "kommentarmallar.md")
		if _, err := os.Stat(mallar); err != nil {
			t.Fatalf("kommentarmallar.md missing for %s: %v", tool, err)
		}
	}
}
