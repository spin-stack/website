// Command commands holds every spin command a hand-written page quotes in its prose to the CLI of
// the release the site documents. refgen holds the ones in shell blocks, to the CLI it builds from
// spin's checkout; this needs no checkout:
//
//	go run ./tools/commands [-spin <binary>]
//
// The CLI is the one the release that versions.yaml pins spin at carries, read with SOURCES_TOKEN,
// as spin is private. It is taken only as the bytes the release's checksums name, and kept in the
// user's cache, a directory a release. The spin installed on the machine is neither used nor
// changed, and a binary given with -spin is refused when it is of another release.
//
// The first line it prints is the binary, for whoever goes on to ask it for a --help; then a line
// for each command the release does not have, with where a page says it. It exits 0 when the
// release has them all, 1 when it does not, and 2 when it could not check them, saying why.
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/spin-stack/go-tools/versions"

	"github.com/spin-stack/website/tools/internal/command"
	"github.com/spin-stack/website/tools/internal/github"
	"github.com/spin-stack/website/tools/internal/pages"
)

// outside is what this asks of the world, which a test replaces.
type outside struct {
	// asset is a file of a repository's release.
	asset func(ctx context.Context, repo, release, name string) ([]byte, error)
	// spin runs the CLI at bin with home as its HOME.
	spin func(bin, home string) command.Runner
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	gh := github.New(os.Getenv("SOURCES_TOKEN"))
	gh.HTTP.Timeout = 10 * time.Minute // the CLI is some 40 MB
	status := run(ctx, os.Args[1:], os.Stdout, os.Stderr, outside{asset: gh.ReleaseAsset, spin: command.Binary})
	stop()
	os.Exit(status)
}

// run is the command, and its exit status.
func run(ctx context.Context, args []string, stdout, stderr io.Writer, world outside) int {
	missing, err := check(ctx, args, stdout, stderr, world)
	switch {
	case errors.Is(err, flag.ErrHelp):
		return 0
	case err != nil:
		fmt.Fprintln(stderr, "commands:", err)
		return 2
	case missing > 0:
		return 1
	}
	return 0
}

// check is how many of the commands the pages quote the release does not have, each said on
// stdout.
func check(ctx context.Context, args []string, stdout, stderr io.Writer, world outside) (int, error) {
	fs := flag.NewFlagSet("commands", flag.ContinueOnError)
	fs.SetOutput(stderr)
	file := fs.String("file", versions.File, "the versions.yaml that pins spin")
	docs := fs.String("docs", "src/content/docs", "the pages")
	bin := fs.String("spin", "", "the CLI to check against, of the release the site documents (default: the release's own)")
	cache := fs.String("cache", "", "where each release's CLI is kept (default: website-docs-sync in the user's cache directory)")
	if err := fs.Parse(args); err != nil {
		return 0, err
	}
	if fs.NArg() > 0 {
		return 0, fmt.Errorf("%s: it takes no argument, and checks the checkout it is run in", fs.Arg(0))
	}
	pinned, err := versions.Load(*file)
	if err != nil {
		return 0, fmt.Errorf("is this a checkout of the website? %w", err)
	}
	spin, err := pinned.Get("spin")
	if err != nil {
		return 0, fmt.Errorf("%s pins no spin: is this a checkout of the website? %w", *file, err)
	}
	if *cache == "" {
		user, err := os.UserCacheDir()
		if err != nil {
			return 0, err
		}
		*cache = filepath.Join(user, "website-docs-sync")
	}
	dir := filepath.Join(*cache, spin.Version)
	home := filepath.Join(dir, "home")
	if err := os.MkdirAll(home, 0o755); err != nil {
		return 0, err
	}
	if *bin == "" {
		*bin = filepath.Join(dir, "spin")
		if err := take(ctx, world, spin, *bin); err != nil {
			return 0, fmt.Errorf("could not take spin %s from its release (spin is private: SOURCES_TOKEN reads it, and gh auth token gives one): %w", spin.Version, err)
		}
	}
	exec := world.spin(*bin, home)
	is, err := release(exec)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", *bin, err)
	}
	if is != spin.Version {
		return 0, fmt.Errorf("%s is of %s, and the site documents %s: leave -spin out to take that release's", *bin, is, spin.Version)
	}
	fmt.Fprintf(stdout, "spin: %s (%s)\n", *bin, spin.Version)
	return checkPages(*docs, command.New(exec), stdout)
}

// checkPages holds each command quoted on the pages under docs to cli.
func checkPages(docs string, cli *command.CLI, stdout io.Writer) (int, error) {
	// A CLI whose help is read as listing nothing would have every command pass.
	if why, err := cli.Check([]string{"no-such-command-xyz"}); err != nil {
		return 0, err
	} else if why == "" {
		return 0, errors.New("a command no spin has was taken for one: the CLI's help is not read as it is written")
	}
	quoted, missing := 0, 0
	err := pages.Hand(docs, func(path string, raw []byte) error {
		for _, q := range quotes(raw) {
			quoted++
			for _, words := range command.Split(q.text) {
				if len(words) == 0 || words[0] != "spin" {
					continue
				}
				why, err := cli.Check(words[1:])
				if err != nil {
					return fmt.Errorf("%s:%d: %w", path, q.line, err)
				}
				if why != "" {
					missing++
					fmt.Fprintf(stdout, "%s:%d: %s\n", path, q.line, why)
				}
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	if quoted == 0 {
		return 0, fmt.Errorf("no `spin ...` command is quoted under %s: nothing was checked", docs)
	}
	fmt.Fprintf(stdout, "commands: %d quoted, %d the release does not have\n", quoted, missing)
	return missing, nil
}

// quote is a command as a page's prose has it, and the line it starts at.
type quote struct {
	line int
	text string
}

var (
	quoteStart = regexp.MustCompile("`(spin\\s+[a-z-][^`]*)")
	// Where a quote goes on in the page's next line, a block quote's mark is not a word of it.
	wrapped = regexp.MustCompile(`\n[ \t>]*`)
)

// quotes are the commands a page quotes inline, as `spin ssh`. One may go on in the next line, and
// not past a blank one, which ends the paragraph of a quote nobody closed.
func quotes(raw []byte) []quote {
	var out []quote
	for _, at := range quoteStart.FindAllSubmatchIndex(raw, -1) {
		text, _, _ := strings.Cut(string(raw[at[2]:at[3]]), "\n\n")
		out = append(out, quote{
			line: 1 + bytes.Count(raw[:at[0]], []byte("\n")),
			text: wrapped.ReplaceAllString(text, " "),
		})
	}
	return out
}

// release is the release the CLI says it is of, the last word of the first line of its version.
func release(spin command.Runner) (string, error) {
	out, err := spin("version")
	if err != nil {
		return "", fmt.Errorf("spin version: %w", err)
	}
	first, _, _ := strings.Cut(string(out), "\n")
	return first[strings.LastIndex(first, " ")+1:], nil
}

// take puts the CLI of e's release for this machine at bin, unless one is there. What the release's
// checksums do not name is never at bin, not for a moment: the next run would use it.
func take(ctx context.Context, world outside, e versions.Entry, bin string) error {
	if _, err := os.Stat(bin); !errors.Is(err, os.ErrNotExist) {
		return err
	}
	repo := strings.TrimPrefix(e.Source, "https://github.com/")
	name := "spin-" + runtime.GOOS + "-" + runtime.GOARCH
	sums, err := world.asset(ctx, repo, e.Version, "checksums.txt")
	if err != nil {
		return err
	}
	want := ""
	for line := range strings.Lines(string(sums)) {
		if f := strings.Fields(line); len(f) == 2 && f[1] == name {
			want = f[0]
		}
	}
	if want == "" {
		return fmt.Errorf("the release's checksums name no %s", name)
	}
	raw, err := world.asset(ctx, repo, e.Version, name)
	if err != nil {
		return err
	}
	if got := sha256.Sum256(raw); hex.EncodeToString(got[:]) != want {
		return fmt.Errorf("%s is not what the release's checksums say", name)
	}
	part, err := os.MkdirTemp(filepath.Dir(bin), "part-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(part)
	if err := os.WriteFile(filepath.Join(part, "spin"), raw, 0o755); err != nil {
		return err
	}
	return os.Rename(filepath.Join(part, "spin"), bin)
}
