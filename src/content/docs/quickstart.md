---
title: Quickstart
metaTitle: "Spinbox quickstart: workspace, snapshot, diff, rollback"
description: Log in to an installation, create a workspace, take a snapshot, change something, see the diff, and go back.
reads:
  - "spin:cmd/cli/cmd/auth.go@v20270102.01"
  - "spin:cmd/cli/cmd/sshkey.go@v20270102.01"
  - "spin:cmd/cli/cmd/snapshot.go@v20270102.01"
  - "spin:cmd/cli/cmd/port.go@v20270102.01"
---

This page uses an installation that already exists. To make one, see
[Install on AWS](/aws/overview/); to try Spinbox on one Linux machine without one, see
[Try it on one machine](/overview/one-machine/).

You need the address of the installation's dashboard, `https://app.<domain>`, and an account
on it. Ask whoever runs it, or log in with the first administrator's account if you installed
it.

## 1. Get the CLI

The CLI is a single binary of your installation's release, for Linux and macOS:
[Install](/use/cli/#install) says where to get the one for your machine. Put it on your `PATH` as
`spin`:

```bash
chmod +x spin-linux-amd64
sudo mv spin-linux-amd64 /usr/local/bin/spin
spin version
```

## 2. Log in

```bash
spin login --endpoint https://app.<domain>
```

The CLI prints a page's address and a code, and opens the page in your browser where it can. Sign
in there, from this machine or any other, enter the code, and the CLI is logged in. The page also
[adds this computer's SSH key with your passkey](<feature:A computer's key is added as it signs in, with the passkey that authorizes it, and as it first connects>),
registering your first passkey if you have none. `spin whoami` shows who you are, and [`spin smoke` checks the installation does](<feature:A smoke test of what an installation's API promises, with a workspace of its own>)
what this page expects, with a workspace of its own that it erases.

## 3. Create a workspace

```bash
spin workspace create demo
```

The workspace starts from the installation's default image, with its default CPU, memory and
disk, and the command returns once it is running. If no runner is up, it is `WAITING`
(*Waiting to start* in the dashboard) for the few minutes one takes to start, and the command
waits that out too; `--no-wait` returns at once.

A workspace lets you in with an SSH key you added with your passkey: the one this machine offered
as you logged in. A key it connects with that you have not added is added the first time it
connects, with your passkey in the browser, and `spin ssh-key add` adds any other of a type that
logs in. See
[Who gets into your workspaces](/use/access/). `spin ssh` runs your own `ssh`, which has to be
[OpenSSH 10.6 or newer](/use/editors/#spin-ssh): `spin setup` says whether it is, and how to get one.

```bash
spin workspace list
spin ssh demo
```

You are `spin`, with `sudo` and no password, inside a virtual machine of your own, running Ubuntu.

A workspace reaches only what its network policies allow. A new installation's workspaces reach
[the sites development tools use](/concepts/network/#what-a-new-installation-starts-with), and an
administrator may say others, or none at all. To see
which policies the installation has, and to create a workspace that runs under one of them:

```bash
spin workspace policies
spin workspace create online --policy <policy>
```

See [Network and egress](/concepts/network/).

## 4. Take a snapshot

Back on your machine:

```bash
spin snapshot create demo --note "clean"
spin snapshot list demo
```

A snapshot is a point to come back to, and the command returns once it is published. Add
`--with-memory` to keep the running processes too.

## 5. Change something, and see what changed

```bash
spin exec demo -- sudo sh -c 'echo hello > /etc/greeting; rm /etc/issue; echo "# edited" >> /etc/hosts'
spin snapshot create demo --note "after"
spin snapshot diff <after-id> --from <clean-id> --under /etc
```

A snapshot goes by its id alone, which `spin snapshot list demo` shows. The diff lists every file
added (`A`), removed (`D`), modified (`M`) or changed type (`T`) between the two snapshots: here,
`/etc/greeting` added, `/etc/issue` removed and `/etc/hosts` modified. It runs in a separate machine,
so the workspace does not need to be running. `--under` narrows it to one directory; installing a
package alone changes tens of thousands of files.

## 6. Go back

A disk restore needs the workspace stopped:

```bash
spin workspace stop demo
spin workspace restore demo <clean-id> --start
```

The restore asks first, and says since when what the workspace wrote is lost. `--start` starts it
on the restored disk. The disk is back to the snapshot. Anything written after the snapshot is given up, unless a
snapshot was taken after it: the `after` snapshot is still there, so
`spin workspace restore demo <after-id>` undoes this restore. What the disk wrote after its last
snapshot is lost.

To go back with the processes as they were, take the snapshot with `--with-memory`, then:

```bash
spin workspace restore demo <snapshot-id> --with-memory
```

## 7. Open a port

Start a web server in the workspace and publish its port:

```bash
spin exec demo -- sh -c 'nohup sh -c "while true; do printf \"HTTP/1.0 200 OK\r\n\r\nhello\n\" | nc -l 8000; done" >/dev/null 2>&1 &'
spin port publish demo 8000
```

It is at `https://8000-demo.ws.<domain>`, and only you can open it.
[`spin port forward demo 8000`](/concepts/ports/#from-your-own-machine) reaches it from this computer
instead, published or not. See [Ports and sharing](/concepts/ports/) to let others in.

## 8. Clean up

```bash
spin workspace delete demo
```

It asks first, and stops a workspace that runs before it deletes it. Do the same for `online` if you
created it. Where the installation keeps a trash, the workspace goes there with its disk, and
`spin workspace undelete demo` brings it back; `--permanently` erases it now.

## Next

- [Workspaces](/concepts/workspaces/) and [Snapshots and rollback](/concepts/snapshots/)
- [Editors and SSH](/use/editors/): VS Code, `ssh`, `scp` and `rsync`
- [Automation and API keys](/use/agents/): API keys and JSON output
