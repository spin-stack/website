package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spin-stack/website/tools/internal/command"
)

// A CLI answers a command it does not have with the help of the one above it, as cobra does: a name
// taken from a help by mistake fails there, and is not walked again under itself without end.
func TestANameThatIsNoCommandEndsTheWalk(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "spin")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nprintf 'Usage:\\n  spin [command]\\n\\nNew section:\\n  spin help output  What it writes\\n'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := cliPages(command.New(command.Binary(bin, t.TempDir()))); err == nil || !strings.Contains(err.Error(), "spin spin is no command") {
		t.Errorf("cliPages = %v, want it to name spin spin", err)
	}
}
