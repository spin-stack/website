package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spin-stack/website/tools/internal/command"
)

// Commands the CLI carries that are not the product's: cobra's own. A page may quote one, and none
// has a page.
var cliSkip = map[string]bool{"help": true, "completion": true}

// documented are the commands of a help that have a page, or a section of one.
func documented(h command.Help) []command.Sub {
	return slices.DeleteFunc(slices.Clone(h.Subs), func(c command.Sub) bool { return cliSkip[c.Name] })
}

// buildCLI builds the CLI from the checkout into dir. A release that keeps the protos' Go, the
// OpenAPI document and sqlc's queries out of git has its own task make them first, whatever else
// git keeps of their directories; an older one carries them committed.
func buildCLI(spin, dir string) (string, error) {
	if tracked, err := git(spin, "ls-files", "gen/go/*.pb.go"); err != nil {
		return "", err
	} else if tracked == "" {
		gen := exec.Command("task", "generate:go")
		gen.Dir = spin
		gen.Stdout, gen.Stderr = os.Stderr, os.Stderr
		if err := gen.Run(); err != nil {
			return "", fmt.Errorf("generating what spin's build needs in %s: %w", spin, err)
		}
	}
	bin := filepath.Join(dir, "spin")
	build := exec.Command("go", "build", "-o", bin, "./cmd/cli")
	build.Dir = spin
	build.Stderr = os.Stderr
	if err := build.Run(); err != nil {
		return "", fmt.Errorf("building the CLI in %s: %w", spin, err)
	}
	return bin, nil
}

// cliPages writes a page per top-level command, each holding the --help of it and of every
// command under it. The help is the CLI's own words, so the page cannot say a flag the binary
// does not have.
func cliPages(cli *command.CLI) (map[string][]byte, error) {
	top, err := cli.Help()
	if err != nil {
		return nil, err
	}
	pages := map[string][]byte{}
	var index strings.Builder
	index.WriteString(frontmatter("spin:cmd/cli", "CLI", "The spin CLI: every command, as its --help says it", "Every command of the spin CLI, as its own --help says it: workspaces, snapshots, ports, keys, teams and administration.", 0))
	index.WriteString("The `spin` command line, one page per command. Each page is the command's own `--help`, " +
		"and the help of every command under it.\n\n```\n" + top.Text + "```\n\n")
	for i, c := range documented(top) {
		var b strings.Builder
		b.WriteString(frontmatter("spin:cmd/cli", "spin "+c.Name, cliMetaTitle(c), cliDescription(c), i+1))
		if err := walk(cli, []string{c.Name}, &b, 1); err != nil {
			return nil, err
		}
		pages[filepath.Join("cli", c.Name+".md")] = []byte(b.String())
		fmt.Fprintf(&index, "- [`spin %s`](/reference/cli/%s/): %s\n", c.Name, c.Name, c.Short)
	}
	pages[filepath.Join("cli", "index.md")] = []byte(index.String())
	return pages, nil
}

// cliMetaTitle is a command's title in a search result: what its help says it does, or, where
// that is a sentence too long for one, what the page holds.
func cliMetaTitle(c command.Sub) string {
	t := "spin " + c.Name + ": " + c.Short
	if len(t) > 50 {
		t = "spin " + c.Name + ": usage and flags"
	}
	return t + " | Spinbox CLI"
}

// cliDescription is a command's line in llms.txt and in a search result: its help's own short
// line, and what the page holds when there is room for it.
func cliDescription(c command.Sub) string {
	d := "spin " + c.Name + ": " + c.Short + "."
	if more := " Its usage and flags, from the CLI's own help."; len(d+more) <= maxDescription {
		d += more
	}
	return d
}

// walk writes a command's help, and under it each command below it with a heading a level
// deeper: the page's title is the top command, so the commands under it are its sections (h2).
func walk(cli *command.CLI, path []string, b *strings.Builder, depth int) error {
	h, err := cli.Help(path...)
	if err != nil {
		return err
	}
	if depth > 1 {
		fmt.Fprintf(b, "%s spin %s\n\n", strings.Repeat("#", depth), strings.Join(path, " "))
	}
	fmt.Fprintf(b, "```\n%s```\n\n", h.Text)
	for _, c := range documented(h) {
		if err := walk(cli, append(append([]string{}, path...), c.Name), b, depth+1); err != nil {
			return err
		}
	}
	return nil
}
