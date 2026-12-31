---
name: website-docs-sync
description: "Brings this site up to a spin release: moves the pins, regenerates the reference, corrects the hand-written pages against the source and that release's CLI, and opens one pull request to main. Use for: are the docs current, validate the docs, why is the sync red; la documentación está al día, actualizar el website."
---

# Website docs against a spin release

The site holds itself to spin: `refgen` writes `reference/`, and fails on each hand-written line that
the sources no longer support. This skill is the run around it.

**First, the source.** The pages are checked against spin's source: if
`gh repo view spin-stack/spin` fails, stop and say so, because no page can be verified without it.

Then read `AGENTS.md` at the root. It holds the rules for every edit below, and it wins over this
file.

## 1. Look at the state

```bash
gh release list -R spin-stack/spin -L 3
gh api repos/spin-stack/website/contents/versions.yaml -H 'Accept: application/vnd.github.raw' | grep -A3 'name: spin$'
gh pr list -R spin-stack/website --state open
gh api repos/spin-stack/website/compare/main...sync/sources --jq '"sync/sources: \(.ahead_by) ahead of main, \(.behind_by) behind"'
gh run list -R spin-stack/website --workflow sync.yml --status completed -L 3
```

The site documents spin's newest release, whatever `spin` is installed here.

| What you see | What to do |
|---|---|
| main pins the newest release, and no pull request is open for it | The pins are current. Asked only that, answer with the two versions and stop. Asked to validate the pages, branch from `origin/main` and go to step 3. |
| An open `docs/spin-*` pull request | Somebody is on it. Say who, and continue it only if the user says so. |
| An open pull request of `sync/sources`, and the branch is 0 behind main | Its pins and its reference are good. Branch from `origin/sync/sources` and go to step 3. |
| The same, but the branch is behind main | Do not build on it. Branch from `origin/main`. |
| No open pull request of `sync/sources` | The branch is a leftover, whatever it holds. Branch from `origin/main`. |

**If the last sync run failed**, nothing moves the site until somebody does. Name the failing step
to the user, as a finding apart from the pages:

```bash
gh run view <id> -R spin-stack/website --json jobs --jq '.jobs[].steps[] | select(.conclusion == "failure") | .name'
```

A failed `Bump the pins` will fail in step 2 as well: fix that first. A failure of a token is the
owner's to repair, and does not stop the run.

## 2. Move the pins

```bash
work=${XDG_CACHE_HOME:-$HOME/.cache}/website-docs-sync && mkdir -p "$work"
git fetch origin && git worktree add "$work/site" -b docs/spin-<release> <the branch from step 1>
cd "$work/site"
export PATH=$HOME/go/bin:$PATH SOURCES_TOKEN=$(gh auth token)
task sources:bump && grep -A3 'name: spin$' versions.yaml
task reference
```

- **Read the pin back.** `sources:bump` exits 0 and leaves the pin when the release has no
  screenshots yet: its line says `stays at`. Then wait for them or stop, and say which.
- Read the `note` of each entry that moved. Some ask for more, as a package to move with it.
- When `task reference` stops before it reaches the pages (a build, a fetch, a signature), the tool
  is behind the release, not the docs. Fix it at its source, and never skip a check.
- Commit the mechanical part alone, before any edit to a page: the pins, `reference/` and the
  generated data.

## 3. Sort the findings

```bash
task reference:check > "$work/refgen.txt" 2>&1
grep 'changed since' "$work/refgen.txt"                     # stale reads
grep '^refgen:' "$work/refgen.txt" | grep -v 'changed since'  # hard failures
```

If it failed and both lists are empty, it stopped earlier: read the end of the file.

- **A hard failure** is a command, a flag, a board row or a constant that is gone or moved. Find the
  spin commit behind it, `git -C .sources/spin log --oneline <old>..<new> -- <path>`. A removal's
  message says what replaced it.
- **A stale read** names a page, a source file and the `git diff` to read.

## 4. Check the commands in the prose

refgen checks the commands in `bash` blocks. This checks the ones quoted inline, in the checkout and
with the `SOURCES_TOKEN` of step 2:

```bash
task commands
```

It takes the CLI of the release that `versions.yaml` pins, from that release and into its own cache,
and prints its path on the first line. The installed `spin` stays as it is. Use that path for every
`--help` below. Then it prints a line for each command or flag that the release does not have, with
the page and the line that quote it. Task exits 201 for any failure, and the line above Task's own
says which: `exit status 1` is what the release does not have, `exit status 2` is that something could
not be checked, with the reason.

## 5. Read the pages in parallel, write them alone

Give the pages with findings to agents by section, five at most, fewer on a machine in use. **They
read and propose; you are the only writer in the checkout.** Each brief says:

- Read `AGENTS.md`, your pages, and every diff that `refgen.txt` names for them.
- Check each claim against its source line, and each command with `<the path from step 4> <command>
  --help`.
- Change no file. For each correction return the page, the line, the text now, the text proposed, and
  the source file and line that prove it.

For each proposal, open the source line before you write it, and drop what the source does not say.
Then stamp the page, `task reviewed PAGE=src/content/docs/<page>`. Stamp only a page that was read
whole against its diffs. `tools/refgen/figures.txt` and `tools/refgen/unsaid.txt` belong to every
page: edit them last. A constant that moved is one line there, once its value is known to be the same.

## 6. Land it

1. Link from the pages the board rows they now explain. Add to `unsaid.txt` only a built row that
   still has no page.
2. Run step 4 again, then `task check`, until both pass. Commit by section.
3. Push, and open one pull request to `main` that names the release and what changed for a reader.
   The repository is public and spin is not: before you push, read the diff and the messages for
   anything of spin's that the pages do not publish. `task exposure` finds only what is public
   already: run it after. If the sync has a pull request open, say that this one replaces it. Never
   push to `sync/sources`, which the sync writes over.
4. Watch it to the end, `gh pr checks <number> -R spin-stack/website --watch`, and fix what fails. Say
   it is ready only when every check has passed. **The user merges**, unless they told you to.
   Remove the worktree once it is merged.

## Report

The release documented before and after, the state of the pull request's checks, what changed for a
reader page by page, the tool or the sync step that was broken, what an agent proposed and the source
refuted, and the rows still in `unsaid.txt`.
