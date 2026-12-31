package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"github.com/spin-stack/website/tools/internal/pages"
)

// wordsPath is spin's list of the words its CLI, its server and its dashboard never say, each with
// the one they say instead: "host" is a runner, "sign in" is log in.
var wordsPath = filepath.Join("internal", "words", "words.json")

type bannedWord struct {
	word, instead string
	re            *regexp.Regexp
}

func readBanned(spin string) ([]bannedWord, error) {
	raw, err := os.ReadFile(filepath.Join(spin, wordsPath))
	if err != nil {
		return nil, err
	}
	var file struct {
		Banned []struct{ Word, Instead string } `json:"banned"`
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		return nil, fmt.Errorf("%s: %w", wordsPath, err)
	}
	if len(file.Banned) == 0 {
		return nil, fmt.Errorf("%s has no banned words", wordsPath)
	}
	list := make([]bannedWord, len(file.Banned))
	for i, b := range file.Banned {
		// As spin's own test reads them: a whole word, in any case.
		list[i] = bannedWord{b.Word, b.Instead, regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(b.Word) + `\b`)}
	}
	return list, nil
}

// A page's frontmatter lines a reader reads: in a search result, a tab and llms.txt.
var readTitle = regexp.MustCompile(`^(?:title|metaTitle|description): `)

// checkWords holds what a reader reads on a hand-written page - its prose, its title and its
// description - to the words spin says, so a page calls a thing what the dashboard and the CLI
// call it. A page spin wrote (source:) is spin's to correct.
func checkWords(docs, spin string) ([]string, error) {
	list, err := readBanned(spin)
	if err != nil {
		return nil, err
	}
	var bad []string
	say := func(path string, n int, line []byte) {
		for _, b := range list {
			if m := b.re.Find(line); m != nil {
				bad = append(bad, fmt.Sprintf("%s:%d: says %q, which spin says as %q (%s)", path, n, m, b.instead, wordsPath))
			}
		}
	}
	err = pages.Hand(docs, func(path string, raw []byte) error {
		if sourceOf.Match(raw) {
			return nil
		}
		lines := bytes.Split(raw, []byte("\n"))
		for i := 1; i < len(lines) && string(lines[0]) == "---" && string(lines[i]) != "---"; i++ {
			if readTitle.Match(lines[i]) {
				say(path, i+1, lines[i])
			}
		}
		proseLines(raw, func(n int, line []byte) { say(path, n, line) })
		return nil
	})
	return bad, err
}
