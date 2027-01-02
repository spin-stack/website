---
title: Editors and SSH
metaTitle: "Editors and SSH: VS Code, ssh, scp and rsync"
description: Connect to a workspace with spin ssh, plain ssh, scp and rsync, VS Code Remote-SSH, or the terminal in the dashboard.
reads:
  - "spin:cmd/cli/cmd/ssh.go@v20270102.01"
  - "spin:cmd/cli/cmd/sshconfig.go@v20270102.01"
  - "spin:cmd/cli/cmd/code.go@v20270102.01"
  - "spin:cmd/cli/cmd/exec.go@v20270102.01"
  - "spin:cmd/cli/remote/openssh.go@v20270102.01"
  - "spin:dashboard/src/routes/admin/extensions.lazy.tsx@v20270102.01"
---

Every way into a workspace goes through the installation's relay. You never need network access
to the runner or to the workspace, only to `https://app.<domain>`.

## A key that logs in as you

Everything below - `spin ssh`, plain `ssh`, `spin exec`, VS Code - [logs in with an SSH key you
added once, with your passkey](<feature:A key logs in only once its person adds it with a passkey: their own for good, a browser's for twelve hours>).
[A computer's key is added as it logs in, and as it first connects](<feature:A computer's key is added as it signs in, with the passkey that authorizes it, and as it first connects>):
`spin login` offers it, and the page that confirms the login adds it with your passkey. Any other
key of a type that logs in is added the same way from a terminal:

```bash
spin ssh-key add laptop ~/.ssh/id_mldsa44_ed25519.pub
spin ssh-key rename laptop desk
```

[Who gets into your workspaces](/use/access/) says what a passkey is for, which keys log in,
and how a guest is let in.

## `spin ssh`

```bash
spin ssh api
spin ssh api --start                 # start it first if it is stopped
spin ssh api -- -L 8080:localhost:80 # anything after -- goes to ssh
```

You are `spin`, the workspace's user, with `sudo` and no password; `-u` names another. The CLI carries the connection over a WebSocket to the relay, and SSH itself
stays end to end between your client and the workspace's `sshd`. At a terminal you log in to a
session that outlives its connection: where a restore of the workspace resets it, `spin ssh`
connects again. `--no-session` logs in to a shell of its own, and never reconnects.

Your SSH agent and your display stay on your computer, even where your own SSH configuration
forwards them, because root in a workspace could use them while you are connected. To forward the
agent to one session, add `-- -A`.

It runs your own `ssh`, which has to be OpenSSH 10.6 or newer: a workspace proves itself only
with the post-quantum key `ssh-mldsa44-ed25519`, and accepts only the post-quantum key
exchange `mlkem768x25519-sha256`, so `spin ssh`, `spin ssh-config` and `spin code` check your
`ssh` first and refuse an older one before asking anything of the workspace. `spin setup` makes the same
check before any login, and says how to get a newer one on your system.

## Plain `ssh`, `scp` and `rsync`

```bash
spin ssh-config
ssh spin.api
scp ./notes.txt spin.api:/home/spin/
rsync -a ./src/ spin.api:/home/spin/src/
```

`spin ssh-config` writes `~/.spin/ssh/config`, with that key and that key exchange in its block,
and includes it from `~/.ssh/config`; for an older `ssh` it writes nothing, since one would refuse
the whole file over those lines. From then on,
[any program that runs `ssh` reaches a workspace as the hostname `spin.<workspace>`](<feature:SSH keys, and plain ssh to spin.%3Cworkspace%3E>). Each connection
gets a new certificate for your key that is valid for five minutes, so a certificate that leaks
is useless minutes later; what lasts is the key itself, which stays on your machine. Your SSH agent
is not forwarded here either: use `ssh -A`, or set `ForwardAgent yes` for that name above the
`Include` line.

`spin cp ./notes.txt api:/home/spin/` copies with your own `scp`, over the connection `spin ssh` opens,
and needs no SSH config.

It uses the key you name with `-i`, or the first key this machine holds that you have added:
`~/.ssh`'s, a FIDO2 key's among them, then `ssh-agent`'s. If you have added none of them, it takes
`~/.ssh/id_mldsa44_ed25519`, or a security key's `~/.ssh/id_ed25519_sk`, and with neither the CLI
makes an ML-DSA-44 with Ed25519 key of its own. `spin ssh`, `spin exec` and `spin code` add a key they settle on that you have not added before
they connect, opening the page where your passkey confirms it; a key named with `-i`, or one on a
session logged in with an API key, is not added, and the workspace refuses it. The private half never leaves your machine: the control
plane signs a short certificate for the public half, per connection.

## VS Code

```bash
spin code api
spin code api /srv/app --start
```

[This opens VS Code with Remote-SSH](<feature:VS Code over SSH, with the server the installation publishes and nothing downloaded>) at the path you name: by default the project's checkout,
`/workspace/<repository>`, or `/workspace` in a workspace with no project. It needs the `code`
command and one of two extensions: Microsoft's Remote-SSH, or the MIT-licensed Open Remote - SSH.
`--editor` names another editor's command. `spin code` installs and configures neither.

VS Code runs a server in the workspace, built for its own commit. An installation's servers
reach a workspace on a read-only disk its runner attaches, and `~/.vscode-server` on the
workspace's disk holds only links into it, so nothing is downloaded when you connect. No image
carries a server: an administrator publishes them from **Admin → Extensions**.

With Remote-SSH, before VS Code connects, `spin code` asks the workspace whether it has the server for your
VS Code. If it has not, and the installation has published that version, the running workspace
is given it. If the installation has not, it prepares that version first, once for the whole
installation, where an administrator has accepted the server's terms (**Admin → Extensions**).
Otherwise VS Code downloads its own server into the workspace, about 220 MB, and `spin code`
says so before connecting; where the workspace has no room for that download, it refuses and
says what would free it. With Open Remote - SSH, the editor downloads and runs its own server, as
that extension does, and `spin code` writes the SSH config and opens the folder. `spin help editors`
says the same from the terminal, and what an editor that runs `spin` itself asks for.

The server is Microsoft's, and its [licence](https://code.visualstudio.com/license/server)
allows it for an organization's own internal use only. An installation that offers workspaces
to others must not carry it: it leaves VS Code to download its own, under a licence each user
accepts.

Any editor with a remote-over-SSH mode works the same way through `spin ssh-config`.

## The dashboard's terminal

A workspace's page in the dashboard has **Open terminal**, a shell in the browser, over the
same relay.

## Running one command

```bash
spin exec api -- make test
spin exec api -w /srv/app -- git status
spin exec api -- cat build.log > local.log
```

[`spin exec` runs a command in the workspace](<feature:Run a command in a workspace, copy files to and from it>), connects its standard input, output and error to
yours, and exits with its exit status; a failure of spin's own, before or around the command, exits
255, as `ssh` does. The command runs in the project's checkout, or in `/workspace` in a workspace
with no project, unless `-w` names another directory. It gets a terminal only when both ends are
one, so its output is safe to pipe.

`--detach` starts a command that goes on after `spin exec` ends, and prints its run id:

```bash
spin exec api --detach -- make release
spin exec api --status <run-id>    # running, or how it ended, with its last lines
spin exec api --attach <run-id>    # its output from the start, followed until it ends
spin exec api --kill <run-id>
```

## Letting someone else in

`spin workspace share` [lets a person into a workspace of yours, with a key of their own](<feature:Guests of a workspace, let in by its owner with a passkey>):
see [Sharing a workspace](/use/access/#sharing-a-workspace).
