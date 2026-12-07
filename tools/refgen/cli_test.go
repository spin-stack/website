package main

import (
	"reflect"
	"strings"
	"testing"
)

// The commands a help lists, whether cobra lists them as Available Commands or under groups the
// CLI titles, and never an example of the long text above Usage.
func TestAHelpsCommandsAreReadUnderEveryHeading(t *testing.T) {
	for name, tc := range map[string]struct {
		help string
		want []command
	}{
		"cobra's own heading": {
			help: "Take snapshots\n\nUsage:\n  spin snapshot [command]\n\nAvailable Commands:\n  create      Take a snapshot\n  help        Help about any command\n\nFlags:\n  -h, --help   help for snapshot\n",
			want: []command{{"create", "Take a snapshot"}},
		},
		"groups the CLI titles": {
			help: "Start here:\n  spin login   log in\n\nUsage:\n  spin [command]\n\nWork in a workspace:\n  ssh         SSH into a workspace\n  code        Open a workspace in your editor\n\nYou and your team:\n  login       Log in to an installation\n\nAdditional Commands:\n  completion  Generate the autocompletion script\n  version     Print the version\n\nFlags:\n  -h, --help   help for spin\n",
			want: []command{{"ssh", "SSH into a workspace"}, {"code", "Open a workspace in your editor"}, {"login", "Log in to an installation"}, {"version", "Print the version"}},
		},
	} {
		t.Run(name, func(t *testing.T) {
			if got := subcommands(tc.help); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("subcommands = %v, want %v", got, tc.want)
			}
		})
	}
}

// A flag of the root is taken after any command under it, though a command's help no longer
// lists it; a flag no help lists is still refused.
func TestARootFlagIsTakenAfterACommand(t *testing.T) {
	root := "Usage:\n  spin [command]\n\nWork in a workspace:\n  snapshot    Take snapshots\n\nFlags:\n  -o, --output string   Output format\n"
	snapshot := "Usage:\n  spin snapshot [command]\n\nAvailable Commands:\n  diff        Compare two snapshots\n\nFlags:\n  -h, --help   help for snapshot\n"
	diff := "Usage:\n  spin snapshot diff <workspace> <snapshot> [flags]\n\nFlags:\n      --from string   The earlier snapshot\n"
	c := cliHelp{seen: map[string]helpText{
		"":              {text: root, subs: subcommands(root)},
		"snapshot":      {text: snapshot, subs: subcommands(snapshot)},
		"snapshot diff": {text: diff},
	}}
	for args, want := range map[string]string{
		"snapshot diff demo snap-1 -o json":     "",
		"snapshot diff demo snap-1 --from snap": "",
		"snapshot diff demo snap-1 --wait":      "spin snapshot diff has no flag --wait",
	} {
		if got, err := c.check(strings.Fields(args)); err != nil || got != want {
			t.Errorf("check(%s) = %q, %v; want %q", args, got, err, want)
		}
	}
}
