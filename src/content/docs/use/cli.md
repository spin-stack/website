---
title: The CLI
metaTitle: "Install and use the spin CLI"
description: Install the spin CLI, log in, use profiles for several installations, and get JSON output for scripts.
reads:
  - "spin:cmd/cli/cmd/root.go@v20270102.01"
  - "spin:cmd/cli/cmd/auth.go@v20270102.01"
  - "spin:cmd/cli/cmd/errcode.go@v20270102.01"
  - "spin:cmd/cli/cmd/exitcodes.go@v20270102.01"
  - "spin:taskfiles/release.yml@v20270102.01"
---

`spin` is one binary. It does everything the dashboard does for a user, and most of what an
administrator does. Every command is listed, with its
own help, in the [CLI reference](/reference/cli/).

## Install

Your installation serves the CLI of its own release, as `spin-linux-amd64`, `spin-linux-arm64`,
`spin-darwin-arm64` and `spin-darwin-amd64`. Download the one for your machine and put it on your
`PATH`:

```bash
curl -fLo spin https://app.<domain>/cli/spin-linux-amd64
chmod +x spin
sudo mv spin /usr/local/bin/spin
```

The bundles that say who signed the file and how it was built are beside it, under the same name with
`.sigstore.json` and `.provenance.sigstore.json` after it. The same files are in the release's public
package, each under a tag of its own:

```bash
oras pull ghcr.io/spin-stack/spin-release:v20270102.01-spin-linux-amd64
```

`spin version` prints the release it was built from, and the CLI says it on every request. An
installation refuses a CLI of any other release, and says which it runs. A CLI behind it replaces
itself with that release and runs the command again, except a command that had already read its
input, which says so. `spin update` does the same when asked. Where the `spin` on your `PATH` is
not yours to replace, the new one is kept in your cache directory, and the CLI prints the
`sudo install` that puts it in place.

`spin setup` says what is left to do on this computer, and first whether its `ssh` is new enough to reach
a workspace and how to get one that is.

## Log in

```bash
spin login --endpoint https://app.<domain>
```

The CLI prints a URL and a code, and opens the URL in your browser when it can. Log in there,
from this machine or any other, and enter the code; the CLI waits until you have, then keeps the
session in `~/.spin/config.yaml`. The login offers the SSH key this machine connects with, and the
page adds it with your passkey: see [A key that logs in as you](/use/editors/#a-key-that-logs-in-as-you).
An administrator's login [administers the installation](/admin/users/#administrators) only where they
tick, on that page, that it does.

Nothing listens on your machine while it waits, and
`--no-browser` leaves opening the URL to you. `spin whoami` shows who you are, and
`spin logout` forgets the token.

For a machine with no browser, create an API key in the dashboard (Settings → API keys) and use
it instead, read from standard input and never an argument:

```bash
spin login --endpoint https://app.<domain> --token-stdin < key.txt
```

## Several installations

A **profile** is a named login. Every command takes `--profile`, and `SPIN_PROFILE` sets it for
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

A command that asks before it acts, such as `spin workspace delete`, refuses to run where there is
no terminal to ask on. `--yes` answers it.

```bash
spin -o json workspace get api | jq .
```

## Names and ids

Every command that takes a workspace takes its name or its id.

## Waiting

`spin workspace create`, `start` and `stop`, and `spin snapshot create`, wait until what you
asked for is done: the workspace running or stopped, the snapshot published. `--no-wait` returns
at once instead. `--timeout`, which every command takes, or `SPIN_TIMEOUT`, is the longest any
wait lasts. `spin ssh`, `spin exec`, `spin cp`, `spin code` and `spin port forward` take `--start`
to start a stopped workspace first.
