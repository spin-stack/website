package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/spin-stack/website/tools/internal/command"
)

// documented is the release the made-up site documents, and other is another one.
const documented, other = "v20260102.01", "v20260101.01"

// helps are a made-up spin's --help, by the words after spin.
var helps = map[string]string{
	"":            "Usage:\n  spin [command]\n\nIn the kitchen:\n  kettle      Boil water\n  whistle     Call somebody\n\nFlags:\n  -h, --help            Show the help\n  -o, --output string   Output format\n",
	"kettle":      "Usage:\n  spin kettle [command]\n\nCommands:\n  fill        Fill one\n  pour        Pour one\n\nFlags:\n  -h, --help   Show the help\n",
	"kettle fill": "Usage:\n  spin kettle fill <kettle> [flags]\n\nFlags:\n      --water string   How much\n",
	"kettle pour": "Usage:\n  spin kettle pour <kettle> [flags]\n",
	"whistle":     "Usage:\n  spin whistle <tune> [flags]\n",
}

// world is releases to take a spin from, and that spin. A binary's bytes are the release it is of,
// so what runs is what was taken.
type world struct {
	// releases is each release's files.
	releases map[string]map[string][]byte
	// helps is what the CLI prints for each command.
	helps map[string]string
	// homes is every HOME the CLI ran with.
	homes []string
}

func newWorld() *world {
	return &world{releases: map[string]map[string][]byte{}, helps: helps}
}

// publish is a release with a spin for this machine, and its checksums.
func (w *world) publish(release string) {
	name := "spin-" + runtime.GOOS + "-" + runtime.GOARCH
	w.releases[release] = map[string][]byte{
		name:            []byte(release),
		"checksums.txt": fmt.Appendf(nil, "%x  evidence.json\n%x  %s\n", sha256.Sum256(nil), sha256.Sum256([]byte(release)), name),
	}
}

func (w *world) outside() outside {
	return outside{
		asset: func(_ context.Context, repo, release, name string) ([]byte, error) {
			raw, ok := w.releases[release][name]
			if repo != "example/spin" || !ok {
				return nil, fmt.Errorf("%s %s has no %s", repo, release, name)
			}
			return raw, nil
		},
		spin: func(bin, home string) command.Runner {
			w.homes = append(w.homes, home)
			return func(args ...string) ([]byte, error) {
				is, err := os.ReadFile(bin)
				if err != nil {
					return nil, err
				}
				if info, err := os.Stat(bin); err != nil || info.Mode()&0o100 == 0 {
					return nil, errors.New("permission denied")
				}
				if args[0] == "version" {
					return fmt.Appendf(nil, "spin version %s\n  commit: 0a\n", is), nil
				}
				// As cobra does, a command it does not have is answered with the help above it.
				path := args[:len(args)-1]
				for {
					if h, ok := w.helps[strings.Join(path, " ")]; ok {
						return []byte(h), nil
					}
					path = path[:len(path)-1]
				}
			}
		},
	}
}

// site is a checkout of a site that documents a release, with these pages, which the test is then
// in.
func site(t *testing.T, release string, pages map[string]string) {
	t.Helper()
	t.Chdir(t.TempDir())
	write(t, "versions.yaml", fmt.Sprintf("- name: spin\n  kind: git\n  source: https://github.com/example/spin\n  version: %s\n  pin: %s\n  track: github-release\n", release, strings.Repeat("0a", 20)))
	for name, body := range pages {
		write(t, filepath.Join("src/content/docs", name), body)
	}
}

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
}

// ran is what the command does in the site: its exit status, and what it says.
func (w *world) ran(cache string, args ...string) (status int, stdout, stderr string) {
	var out, errs bytes.Buffer
	status = run(context.Background(), append([]string{"-cache", cache}, args...), &out, &errs, w.outside())
	return status, out.String(), errs.String()
}

// What the pages quote is held to the release's commands and flags, and what it does not have is
// said with where a page says it. A page of the reference is refgen's to hold.
func TestAQuotedCommandIsOneTheReleaseHas(t *testing.T) {
	for name, c := range map[string]struct {
		page string
		want []string // the findings
	}{
		"commands it has, with an argument, a value to fill in and flags": {
			"Run `spin kettle fill demo --water 2l`, then `spin whistle <tune> -o json`. See `spin kettle --help`.\n", nil,
		},
		"a command it lacks":           {"Two\nlines.\n\nEmpty it with `spin kettle drain demo`.\n", []string{`use/a.md:4: spin kettle has no command "drain"`}},
		"a flag it lacks":              {"Hurry with `spin kettle fill demo --boil`.\n", []string{"use/a.md:1: spin kettle fill has no flag --boil"}},
		"each place that says it":      {"`spin sieve` or\n`spin sieve`\n", []string{`use/a.md:1: spin has no command "sieve"`, `use/a.md:2: spin has no command "sieve"`}},
		"a quote that goes on":         {"> Empty it with `spin kettle\n>   drain demo`.\n", []string{`use/a.md:1: spin kettle has no command "drain"`}},
		"a quote nobody closed":        {"The `spin kettle\n\nhas no lid.\n", nil},
		"the second command of a pipe": {"Try `spin whistle a | spin sieve`.\n", []string{`use/a.md:1: spin has no command "sieve"`}},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld()
			w.publish(documented)
			site(t, documented, map[string]string{"use/a.md": c.page, "reference/cli/x.md": "`spin nothing-here`\n"})
			status, stdout, stderr := w.ran(t.TempDir())
			lines := strings.Split(strings.TrimSpace(stdout), "\n")
			var want []string
			for _, l := range c.want {
				want = append(want, "src/content/docs/"+l)
			}
			if got := lines[1 : len(lines)-1]; strings.Join(got, "\n") != strings.Join(want, "\n") {
				t.Errorf("found %q, want %q", got, want)
			}
			if wantStatus := min(len(want), 1); status != wantStatus {
				t.Errorf("exit %d, want %d: %s", status, wantStatus, stderr)
			}
		})
	}
}

// With no binary given, the CLI is the documented release's own, its path the first line said; it
// is taken once, and never runs with the home of whoever runs this.
func TestTheCLIIsTheDocumentedReleasesOwn(t *testing.T) {
	w := newWorld()
	w.publish(documented)
	w.publish(other)
	site(t, documented, map[string]string{"use/a.md": "`spin whistle`\n"})
	cache := t.TempDir()
	for _, when := range []string{"the first time", "with the release out of reach"} {
		status, stdout, stderr := w.ran(cache)
		if want := "spin: " + filepath.Join(cache, documented, "spin") + " (" + documented + ")\n"; status != 0 || !strings.HasPrefix(stdout, want) {
			t.Errorf("%s: exit %d, said %q, want it to start %q: %s", when, status, stdout, want, stderr)
		}
		w.releases = nil
	}
	if want := filepath.Join(cache, documented, "home"); !slices.Equal(w.homes, []string{want, want}) {
		t.Errorf("the CLI ran with the homes %q, want %s each time", w.homes, want)
	}
}

// A binary given is the one used, and one of another release is refused, with both named.
func TestABinaryGivenIsOfTheDocumentedRelease(t *testing.T) {
	w := newWorld()
	site(t, documented, map[string]string{"use/a.md": "`spin whistle`\n"})
	write(t, "bin/good", documented)
	write(t, "bin/old", other)
	if status, stdout, stderr := w.ran(t.TempDir(), "-spin", "bin/good"); status != 0 || !strings.HasPrefix(stdout, "spin: bin/good ("+documented+")\n") {
		t.Errorf("exit %d, said %q: %s", status, stdout, stderr)
	}
	status, _, stderr := w.ran(t.TempDir(), "-spin", "bin/old")
	if status != 2 || !strings.Contains(stderr, "bin/old is of "+other+", and the site documents "+documented) {
		t.Errorf("a binary of another release: exit %d: %s", status, stderr)
	}
}

// A download that is not the release's is refused, and is not there for the next run to use.
func TestADownloadThatIsNotTheReleasesIsRefused(t *testing.T) {
	name := "spin-" + runtime.GOOS + "-" + runtime.GOARCH
	for what, c := range map[string]struct {
		spoil func(files map[string][]byte)
		want  string
	}{
		"other bytes":            {func(f map[string][]byte) { f[name] = append(f[name], '!') }, name + " is not what the release's checksums say"},
		"checksums without it":   {func(f map[string][]byte) { f["checksums.txt"] = nil }, "the release's checksums name no " + name},
		"a release without it":   {func(f map[string][]byte) { delete(f, name) }, "has no " + name},
		"a release out of reach": {func(f map[string][]byte) { clear(f) }, "SOURCES_TOKEN"},
		"a CLI of another release": {func(f map[string][]byte) {
			f[name], f["checksums.txt"] = []byte(other), fmt.Appendf(nil, "%x  %s\n", sha256.Sum256([]byte(other)), name)
		}, "is of " + other},
	} {
		t.Run(what, func(t *testing.T) {
			w := newWorld()
			w.publish(documented)
			c.spoil(w.releases[documented])
			site(t, documented, map[string]string{"use/a.md": "`spin whistle`\n"})
			cache := t.TempDir()
			for _, when := range []string{"the first run", "the next"} {
				if status, stdout, stderr := w.ran(cache); status != 2 || stdout != "" || !strings.Contains(stderr, c.want) {
					t.Errorf("%s: exit %d, said %q: %s; want 2 and %q", when, status, stdout, stderr, c.want)
				}
			}
		})
	}
}

// What could not be checked is said, and is no pass.
func TestWhatCouldNotBeCheckedIsNoPass(t *testing.T) {
	page := map[string]string{"use/a.md": "`spin whistle`\n"}
	for what, c := range map[string]struct {
		pages map[string]string
		spoil func(t *testing.T, w *world)
		args  []string
		want  string
	}{
		"no command quoted": {pages: map[string]string{"use/a.md": "No command here.\n"}, want: "no `spin ...` command is quoted under src/content/docs"},
		"no pages":          {pages: nil, want: "src/content/docs"},
		"a page that cannot be read": {pages: page, want: "use/gone.md", spoil: func(t *testing.T, _ *world) {
			if err := os.Symlink("nowhere", "src/content/docs/use/gone.md"); err != nil {
				t.Fatal(err)
			}
		}},
		"a folder that is not the site": {pages: page, want: "is this a checkout of the website?", spoil: func(t *testing.T, _ *world) { t.Chdir(t.TempDir()) }},
		"a site that pins no spin": {pages: page, want: "versions.yaml pins no spin", spoil: func(t *testing.T, _ *world) {
			raw, err := os.ReadFile("versions.yaml")
			if err != nil {
				t.Fatal(err)
			}
			write(t, "versions.yaml", strings.Replace(string(raw), "name: spin", "name: sieve", 1))
		}},
		"a help that lists no command": {pages: page, want: "a command no spin has was taken for one", spoil: func(_ *testing.T, w *world) {
			w.helps = map[string]string{"": "Usage:\n  spin <words>\n"}
		}},
		"a help that is another command's": {pages: page, want: "use/a.md:1: spin whistle is no command", spoil: func(_ *testing.T, w *world) {
			w.helps = map[string]string{"": helps[""]}
		}},
		"a checkout given as an argument": {pages: page, args: []string{"../site"}, want: "../site: it takes no argument"},
		"a flag it does not have":         {pages: page, args: []string{"-sieve"}, want: "-sieve"},
	} {
		t.Run(what, func(t *testing.T) {
			w := newWorld()
			w.publish(documented)
			site(t, documented, c.pages)
			if c.spoil != nil {
				c.spoil(t, w)
			}
			if status, _, stderr := w.ran(t.TempDir(), c.args...); status != 2 || !strings.Contains(stderr, c.want) {
				t.Errorf("exit %d: %s; want 2 and %q", status, stderr, c.want)
			}
		})
	}
}

func TestHelpIsNoFailure(t *testing.T) {
	if status, _, stderr := newWorld().ran("", "-h"); status != 0 || !strings.Contains(stderr, "Usage of commands") {
		t.Errorf("exit %d: %s", status, stderr)
	}
}
