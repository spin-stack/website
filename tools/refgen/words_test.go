package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// A page is held to spin's banned words where a reader reads it - its title, its description and
// its prose - and not in a command, a code span, a link's target or a word that only contains one.
func TestAPageSaysWhatSpinSays(t *testing.T) {
	spin, docs := t.TempDir(), t.TempDir()
	write := func(path, text string) {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(spin, wordsPath), `{"banned": [{"word": "host", "instead": "runner"}, {"word": "sign in", "instead": "log in"}]}`)
	write(filepath.Join(docs, "page.md"), "---\ntitle: Hosts\ndescription: How you Sign in.\n---\n\n"+
		"A workspace waits for a host.\n"+
		"Its hostname and `spin admin host` are names.\n"+
		"See [runners](/concepts/hosts/).\n"+
		"```bash\nspin sign in --host x\n```\n")
	write(filepath.Join(docs, "spins.md"), "---\ntitle: A host\nsource: spin:docs/x.md\n---\n\nA host.\n")

	bad, err := checkWords(docs, spin)
	if err != nil {
		t.Fatal(err)
	}
	page := filepath.Join(docs, "page.md")
	want := []string{
		page + `:3: says "Sign in", which spin says as "log in" (internal/words/words.json)`,
		page + `:6: says "host", which spin says as "runner" (internal/words/words.json)`,
	}
	if !reflect.DeepEqual(bad, want) {
		t.Errorf("checkWords =\n%q\nwant\n%q", bad, want)
	}
}
