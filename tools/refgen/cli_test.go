package main

import (
	"reflect"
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
