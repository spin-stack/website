// Package command reads the commands the site's pages quote, and holds them to the spin CLI as
// its own --help describes it.
package command

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
)

// Runner runs the CLI with args and gives what it prints on standard output. A test's is its own,
// and needs no binary.
type Runner func(args ...string) ([]byte, error)

// Binary runs the CLI at bin with home as its HOME, so that no profile of whoever runs this
// reaches it, or the page.
func Binary(bin, home string) Runner {
	return func(args ...string) ([]byte, error) {
		cmd := exec.Command(bin, args...)
		cmd.Env = []string{"HOME=" + home, "PATH=" + os.Getenv("PATH"), "NO_COLOR=1"}
		return cmd.Output()
	}
}

// Sub is a command a help lists under its own.
type Sub struct{ Name, Short string }

// Help is what a command's --help prints, and the commands it lists.
type Help struct {
	Text string
	Subs []Sub
}

// CLI is the spin CLI as its --help says it is, each help asked for once.
type CLI struct {
	run  Runner
	seen map[string]Help
}

// New is the CLI that run runs.
func New(run Runner) *CLI { return &CLI{run: run, seen: map[string]Help{}} }

// Help is `spin <path> --help`, with the commands cobra lists under it.
func (c *CLI) Help(path ...string) (Help, error) {
	name := strings.Join(append([]string{"spin"}, path...), " ")
	if h, ok := c.seen[name]; ok {
		return h, nil
	}
	out, err := c.run(append(append([]string{}, path...), "--help")...)
	if err != nil {
		return Help{}, fmt.Errorf("%s --help: %w", name, err)
	}
	// Asked of a command it does not have, cobra answers with the help of the one above it, whose
	// list has that name again: taken as a command, the walk would never end.
	if !strings.Contains(string(out), "Usage:\n  "+name) {
		return Help{}, fmt.Errorf("%s is no command: it was taken for one from the help above it", name)
	}
	h := Help{Text: string(out), Subs: subcommands(string(out))}
	// Read as a command that takes arguments, it would have every command under it pass unchecked.
	if len(h.Subs) == 0 && strings.Contains(h.Text, "\n  "+name+" [command]\n") {
		return Help{}, fmt.Errorf("%s --help says it has commands, and none could be read from it", name)
	}
	c.seen[name] = h
	return h, nil
}

// Check walks the arguments the way cobra does: commands while the one reached has commands
// under it, then flags anywhere until "--". It says what the CLI would refuse, or "".
func (c *CLI) Check(args []string) (string, error) {
	name := "spin"
	var path []string
	h, err := c.Help()
	if err != nil {
		return "", err
	}
	// The root's flags are persistent: every command under it takes them, and its help no longer
	// lists them as Global Flags.
	global := flagsOf(h.Text)
	flags := global
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			break
		}
		if strings.HasPrefix(a, "-") && a != "-" {
			flag, inline := strings.CutPrefix(a, "--")
			if !inline {
				flag = strings.TrimPrefix(a, "-")
			}
			flag, _, hasValue := strings.Cut(flag, "=")
			f, ok := flags[flag]
			if !ok {
				return fmt.Sprintf("%s has no flag %s", name, a), nil
			}
			if f.value && !hasValue {
				i++
			}
			continue
		}
		// A placeholder is an argument a reader fills in, never a command's name.
		if len(h.Subs) == 0 || placeholder.MatchString(a) {
			continue
		}
		known := false
		for _, s := range h.Subs {
			known = known || s.Name == a
		}
		if !known {
			return fmt.Sprintf("%s has no command %q", name, a), nil
		}
		path = append(path, a)
		name += " " + a
		if h, err = c.Help(path...); err != nil {
			return "", err
		}
		flags = flagsOf(h.Text)
		for long, f := range global {
			if _, own := flags[long]; !own {
				flags[long] = f
			}
		}
	}
	return "", nil
}

// Cobra's sections under Usage that list no command. Every other one does: Available Commands,
// Additional Commands, or a group the CLI titles itself ("Work in a workspace:").
var notCommands = map[string]bool{"Aliases:": true, "Examples:": true, "Flags:": true, "Global Flags:": true, "Additional help topics:": true, "More help:": true}

// subcommands are the commands a help lists, in its order. Only below Usage: the long text
// above it may hold an indented example ("  spin login") that is no section of cobra's.
func subcommands(text string) []Sub {
	var subs []Sub
	usage, in := false, false
	for line := range strings.Lines(text) {
		line = strings.TrimRight(line, "\n")
		switch {
		case line == "Usage:":
			usage = true
		case !usage:
		case line != "" && line[0] != ' ' && strings.HasSuffix(line, ":"):
			in = !notCommands[line]
		case strings.TrimSpace(line) == "":
			in = false
		case in:
			name := strings.Fields(line)[0]
			subs = append(subs, Sub{Name: name, Short: strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), name))})
		}
	}
	return subs
}

type flagSpec struct{ value bool }

// A cobra flag line: "  -o, --output string   text" or "      --wait   text". The type,
// when there is one, is a single word before the description's run of spaces.
// A flag that takes no value is printed with the values it may be given, --wait[=true|false].
var flagLine = regexp.MustCompile(`^\s+(?:-(\w), )?--([\w-]+)(?:\[=[^\]\s]*\])?(?: (\w+))?(?:\s{2,}|$)`)

// flagsOf reads the flags a command's help lists, its own and the global ones, by long name
// and by short.
func flagsOf(help string) map[string]flagSpec {
	flags := map[string]flagSpec{}
	in := false
	sc := bufio.NewScanner(strings.NewReader(help))
	for sc.Scan() {
		line := sc.Text()
		if strings.HasSuffix(line, "Flags:") {
			in = true
			continue
		}
		if !in {
			continue
		}
		m := flagLine.FindStringSubmatch(line)
		if m == nil {
			in = strings.TrimSpace(line) != ""
			continue
		}
		f := flagSpec{value: m[3] != ""}
		flags[m[2]] = f
		if m[1] != "" {
			flags[m[1]] = f
		}
	}
	return flags
}
