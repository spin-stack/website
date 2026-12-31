package command

import (
	"slices"
	"testing"
)

// A placeholder is a word: what follows it is still read, where a redirection's target is not.
func TestSplitKeepsWhatFollowsAPlaceholder(t *testing.T) {
	for line, want := range map[string][]string{
		"spin login --endpoint https://app.<domain> --token <api-key>": {"spin", "login", "--endpoint", "https://app.<domain>", "--token", "<api-key>"},
		"spin exec api -- cat build.log > local.log":                   {"spin", "exec", "api", "--", "cat", "build.log"},
		"spin login --token-stdin < key.txt":                           {"spin", "login", "--token-stdin"},
	} {
		got := Split(line)
		if len(got) != 1 || !slices.Equal(got[0], want) {
			t.Errorf("%s: %q, want %q", line, got, want)
		}
	}
}
