package command

import (
	"regexp"
	"strings"
)

// placeholder is a value a page leaves to its reader, <workspace> or <api-key>: part of a word,
// where a bare < or > is a redirection.
var placeholder = regexp.MustCompile(`^<[A-Za-z][\w-]*>`)

// Split is a line of shell as its commands, each its words with the quotes removed: a pipe
// or a list operator starts the next one, a redirection's target is nobody's word, a
// placeholder is a word like any other, and a comment ends the line.
func Split(s string) [][]string {
	var cmds [][]string
	var words []string
	var w strings.Builder
	inWord, redirect := false, false
	var quote rune
	endWord := func() {
		if inWord && !redirect {
			words = append(words, w.String())
		}
		if inWord {
			redirect = false
		}
		w.Reset()
		inWord = false
	}
	skip := 0
	for i, r := range s {
		if skip > 0 {
			skip--
			w.WriteRune(r)
			continue
		}
		switch {
		case quote == 0 && r == '<' && placeholder.MatchString(s[i:]):
			// Its runes are ASCII, so the bytes matched are the runes to take.
			skip = len(placeholder.FindString(s[i:])) - 1
			w.WriteRune(r)
			inWord = true
			continue
		case quote != 0:
			if r == quote {
				quote = 0
			} else {
				w.WriteRune(r)
			}
			continue
		case r == '\'' || r == '"':
			quote = r
			inWord = true
			continue
		case r == ' ' || r == '\t':
			endWord()
			continue
		case !inWord && r == '#':
			endWord()
			return append(cmds, words)
		case r == '<' || r == '>':
			endWord()
			redirect = true
			continue
		case strings.ContainsRune("|;&", r):
			endWord()
			if len(words) > 0 {
				cmds = append(cmds, words)
			}
			words = nil
			continue
		}
		w.WriteRune(r)
		inWord = true
	}
	endWord()
	return append(cmds, words)
}
