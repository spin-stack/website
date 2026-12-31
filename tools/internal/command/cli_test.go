package command

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// printed is a CLI whose --help of each command is what the map holds, by the words after spin. Asked
// of another command, it answers as cobra does: the help of the one above it, and no error.
func printed(helps map[string]string) *CLI {
	return New(func(args ...string) ([]byte, error) {
		path := args[:len(args)-1]
		for {
			if h, ok := helps[strings.Join(path, " ")]; ok {
				return []byte(h), nil
			}
			path = path[:len(path)-1]
		}
	})
}

// The CLI runs with the home it is given and nothing of whoever runs this: a SPIN_ variable or a
// profile of theirs would change what it prints.
func TestTheCLIRunsWithNothingOfWhoeverRunsThis(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "spin")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\necho \"$1 $HOME [$SPIN_KETTLE]\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SPIN_KETTLE", "mine")
	if out, err := Binary(bin, "/a/home")("version"); err != nil || string(out) != "version /a/home []\n" {
		t.Errorf("it printed %q, %v", out, err)
	}
}

// The commands a help lists, whether cobra lists them as Available Commands or under groups the
// CLI titles, and never an example of the long text above Usage.
func TestAHelpsCommandsAreReadUnderEveryHeading(t *testing.T) {
	for name, tc := range map[string]struct {
		help string
		want []Sub
	}{
		"cobra's own heading": {
			help: "Take snapshots\n\nUsage:\n  spin [command]\n\nAvailable Commands:\n  create      Take a snapshot\n  help        Help about any command\n\nFlags:\n  -h, --help   help for spin\n",
			want: []Sub{{"create", "Take a snapshot"}, {"help", "Help about any command"}},
		},
		"groups the CLI titles": {
			help: "Start here:\n  spin login   log in\n\nUsage:\n  spin [command]\n\nWork in a workspace:\n  ssh         SSH into a workspace\n  code        Open a workspace in your editor\n\nYou and your team:\n  login       Log in to an installation\n\nAdditional Commands:\n  completion  Generate the autocompletion script\n  version     Print the version\n\nFlags:\n  -h, --help   help for spin\n\nMore help:\n  spin help output  What -o json writes\n",
			want: []Sub{{"ssh", "SSH into a workspace"}, {"code", "Open a workspace in your editor"}, {"login", "Log in to an installation"}, {"completion", "Generate the autocompletion script"}, {"version", "Print the version"}},
		},
	} {
		t.Run(name, func(t *testing.T) {
			if h, err := printed(map[string]string{"": tc.help}).Help(); err != nil || !slices.Equal(h.Subs, tc.want) {
				t.Errorf("Help lists %v, %v; want %v", h.Subs, err, tc.want)
			}
		})
	}
}

// What the CLI would refuse is said - a command or a flag no help lists - and what it takes is not:
// a flag of the root after any command under it, though a command's help no longer lists it, an
// argument, a value a reader fills in, and cobra's own help and its topics.
func TestCheckSaysWhatTheCLIWouldRefuse(t *testing.T) {
	c := printed(map[string]string{
		"":              "Usage:\n  spin [command]\n\nWork in a workspace:\n  snapshot    Take snapshots\n  help        Show the help of a command\n\nFlags:\n  -o, --output string   Output format\n",
		"help":          "Usage:\n  spin help [command] [flags]\n",
		"snapshot":      "Usage:\n  spin snapshot [command]\n\nAvailable Commands:\n  diff        Compare two snapshots\n\nFlags:\n  -h, --help   help for snapshot\n",
		"snapshot diff": "Usage:\n  spin snapshot diff <workspace> <snapshot> [flags]\n\nFlags:\n      --from string   The earlier snapshot\n",
	})
	for args, want := range map[string]string{
		"snapshot diff demo snap-1 -o json":     "",
		"snapshot diff demo snap-1 --from snap": "",
		"snapshot diff demo snap-1 --wait":      "spin snapshot diff has no flag --wait",
		"snapshot --help":                       "",
		"snapshot <command>":                    "",
		"snapshot merge demo":                   `spin snapshot has no command "merge"`,
		"teleport":                              `spin has no command "teleport"`,
		"--wait":                                "spin has no flag --wait",
		"help output":                           "",
	} {
		if got, err := c.Check(strings.Fields(args)); err != nil || got != want {
			t.Errorf("Check(%s) = %q, %v; want %q", args, got, err, want)
		}
	}
}

// A help that says it has commands and lists none that can be read is an error, at the root and
// under it: taken for a command with arguments, it would let any command under it pass.
func TestAGroupWhoseCommandsCannotBeReadIsAnError(t *testing.T) {
	root := "Usage:\n  spin [command]\n\nAvailable Commands:\n  snapshot    Take snapshots\n"
	for args, helps := range map[string]map[string]string{
		"teleport":       {"": "Usage:\n  spin [command]\n\nCommands: snapshot, teleport\n"},
		"snapshot merge": {"": root, "snapshot": "Usage:\n  spin snapshot [command]\n\nCommands: diff\n"},
	} {
		if got, err := printed(helps).Check(strings.Fields(args)); err == nil {
			t.Errorf("Check(%s) = %q; want an error", args, got)
		}
	}
}

// A flag is read from the help whether it takes a value, takes none, or is printed with the
// values a flag that takes none may be given.
func TestFlagsOfReadsEveryFormAFlagIsPrintedIn(t *testing.T) {
	flags := flagsOf("Usage:\n  spin x [flags]\n\nFlags:\n" +
		"  -h, --help[=true|false]      help for x\n" +
		"      --name string            Workspace name\n" +
		"      --wait[=true|false]      Return once it runs\n" +
		"      --force                  Do not wait\n\nGlobal Flags:\n" +
		"  -o, --output string        text or json\n")
	for name, value := range map[string]bool{"help": false, "h": false, "name": true, "wait": false, "force": false, "output": true, "o": true} {
		f, ok := flags[name]
		if !ok || f.value != value {
			t.Errorf("--%s: read %v, takes a value %v; want read, takes a value %v", name, ok, f.value, value)
		}
	}
}
