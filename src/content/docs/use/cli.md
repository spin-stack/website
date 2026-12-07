---
title: The CLI
metaTitle: "Install and use the spin CLI"
description: Install the spin CLI, sign in, use profiles for several installations, and get JSON output for scripts.
reads:
  - "spin:cmd/cli/cmd/root.go@v20261206.02"
  - "spin:cmd/cli/cmd/auth.go@v20261206.02"
  - "spin:cmd/cli/cmd/errcode.go@v20261206.02"
  - "spin:cmd/cli/cmd/exitcodes.go@v20261206.02"
  - "spin:taskfiles/release.yml@v20261206.02"
---

`spin` is one binary. It does everything the dashboard does for a user, and the
administration of runners and storage for an administrator. Every command is listed, with its
own help, in the [CLI reference](/reference/cli/).

## Install

Each release publishes `spin-linux-amd64`, `spin-linux-arm64`, `spin-darwin-arm64` and
`spin-darwin-amd64`. Download the one for your machine, make it executable and put it on your
`PATH` as `spin`. Each is also in the release's public package, under a tag of its own:

```bash
oras pull ghcr.io/spin-stack/spin-release:v20261206.02-spin-linux-amd64
```

`spin version` prints the release it was built from, and the CLI says it on every request. An
installation refuses a CLI of any other release, and says which it runs. A CLI behind it replaces
itself with that release and runs the command again; `spin update` does the same when asked.

## Sign in

```bash
spin login --endpoint https://app.<domain>
```

The CLI prints a URL and a code, and opens the URL in your browser when it can. Sign in there,
from this machine or any other, and enter the code; the CLI waits until you have, then keeps the
session in `~/.spin/config.yaml`. The login offers the SSH key this machine connects with, and the
page adds it with your passkey: see [A key that logs in as you](/use/editors/#a-key-that-logs-in-as-you).
Nothing listens on your machine while it waits, and
`--no-browser` leaves opening the URL to you. `spin whoami` shows who you are, and
`spin logout` forgets the token.

For a machine with no browser, create an API key in the dashboard (Settings → API Keys) and use
it instead, read from standard input and never an argument:

```bash
spin login --endpoint https://app.<domain> --token-stdin < key.txt
```

## Several installations

A **profile** is a named sign-in. Every command takes `--profile`, and `SPIN_PROFILE` sets it for
a shell:

```bash
spin --profile work login --endpoint https://app.work.example.com
spin --profile work workspace list
```

## Environment

| Variable | What it does |
|---|---|
| `SPIN_ENDPOINT` | The installation to talk to, instead of the profile's |
| `SPIN_TOKEN` | An API key to use instead of a login. No config file is needed. |
| `SPIN_PROFILE` | The profile to use when `--profile` is not given |
| `SPIN_TIMEOUT` | The longest any wait of a command lasts, when `--timeout` is not given |
| `SPIN_CA_CERT` | A CA certificate to trust for the endpoint, for an installation behind a private CA |

## Output for scripts

`-o json` prints one JSON document of what the API answered, and no prose. A command that fails
prints one too, in the answer's place: `{"error": {"code", "message", "action", ...}}`, where
`code` is what a script decides on, `action` what a program does next, and `next` the steps that
would resolve it, each with the command that does it. The exit status says what kind of failure it
was: `spin help exit-codes` lists each, with the codes under it, and `spin help output` says what
every command writes.

```bash
spin -o json workspace get api | jq .
```

## Names and ids

Every command that takes a workspace takes its name or its id.

## Waiting

`spin workspace create`, `start` and `stop`, and `spin snapshot create`, wait until what you
asked for is done: the workspace running or stopped, the snapshot published. `--no-wait` returns
at once instead. `--timeout`, which every command takes, or `SPIN_TIMEOUT`, is the longest any
wait lasts. `spin ssh`, `spin exec` and `spin code` take `--start` to start a stopped workspace
first.
