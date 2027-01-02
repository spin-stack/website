---
title: Your settings
metaTitle: "Your settings: what every workspace of yours applies"
description: What you set once with spin settings and every workspace of yours applies, and when a workspace is given none of it.
reads:
  - "spin:cmd/cli/cmd/settings.go@v20270102.01"
  - "spin:docs/access.md@v20270102.01"
---

Your settings are yours, not a workspace's. You save them once, and
[every workspace you own applies them as you saved them](<feature:The owner's shell, environment, VS Code settings, Taskfile and dotfiles reach the guest as they save them>).
A workspace's own `.spin.yaml` goes over them.

## Seeing them

```bash
spin settings get
```

## Shell and environment

```bash
spin settings set shell /bin/zsh
spin settings set env.EDITOR vim
spin settings set env.GOPROXY direct
```

`shell` is the shell a terminal starts. `env.KEY` sets the environment variable `KEY`, so your
editor is `env.EDITOR`.

## VS Code

```bash
spin settings vscode set editor.fontSize 14
spin settings vscode list
spin settings vscode delete editor.fontSize
```

These are set on the VS Code server of every workspace you start, and they are the dashboard's VS
Code settings: a change in either is the same change. A value is read as JSON where it reads as
JSON, and as a string otherwise.

## Dotfiles

Name a repository, and the command that installs it. The repository is cloned into new workspaces.

```bash
spin settings dotfiles --repo https://github.com/<user>/dotfiles
spin settings dotfiles --repo https://github.com/<user>/dotfiles --branch main --install ./install.sh
spin settings dotfiles --clear
```

Without `--branch` the branch is `main`. Without `--install` the command is `./install.sh`.

## A Taskfile

A startup Taskfile runs when your workspaces start, as you: the user `spin`, with `sudo` for what needs
root. Your dotfiles' install command runs the same way. Check a file before you save it:
`--validate` reads it and saves nothing.

```bash
spin settings taskfile --validate <taskfile.yml>
spin settings taskfile --file <taskfile.yml>
spin settings taskfile --clear
```

## A workspace's own environment

A workspace can hold variables of its own, set when you create it or later. They go over your
environment, in that workspace only: another workspace's environment never reaches it.

```bash
spin workspace create <name> --env <KEY>=<value>
spin workspace update <workspace> --env <KEY>=<value>
```

## When a workspace is not given them

A workspace with a guest in it, or cloned from somebody else's snapshot, is given none of your
dotfiles, environment or Taskfile. Letting a guest into a workspace that already applied them
changes what it holds:
[What you set, and what a workspace applies](/use/access/#what-you-set-and-what-a-workspace-applies)
says what is taken out and what stays.

## Reference

[spin settings](/reference/cli/settings/) lists every command and flag.
[SettingsService](/reference/api/settingsservice/) is the same over the API.
