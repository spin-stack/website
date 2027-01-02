---
title: Workspaces
metaTitle: "Workspaces: states, resources and lifecycle"
description: What a workspace is, its states, its resources and disk, what runs inside it, and how it is started, stopped, suspended and recovered.
reads:
  - "spin:cmd/cli/cmd/workspace.go@v20270102.01"
  - "spin:docs/reconciliation.md@v20270102.01"
  - "spin:docs/workspace-filesystem.md@v20270102.01"
---

A workspace is a virtual machine that belongs to a person, or to a team. It has its own
kernel, root access, a persistent disk and SSH. It runs on a runner, but it is not tied to one:
its disk lives in the installation's bucket, and [it can start again on any runner](<feature:A workspace outlives its runner>).

## Creating one

A workspace starts from an **image** or from a **snapshot**. Both are the same thing
underneath: a published, read-only disk. Creating a workspace clones it, which copies nothing.

```bash
spin workspace create api --size Large
spin workspace create retry --from <snapshot-id>
```

Each returns once the workspace is running; `--no-wait` returns at once.

- **Size.** `--size` names one of the installation's sizes, which `spin workspace sizes` lists;
  without it, the default one. See [Resources](#resources).
- **Name.** Lower-case letters, digits and hyphens, starting with a letter, at most 55
  characters. Names are unique in the installation, because a workspace's name is its hostname.
  Every command takes the name or the id.
- **Image.** Without `--image`, the installation's default: the base image of the machine the
  installation runs, which is Ubuntu. An administrator can limit which images may be used. See
  [Images](/concepts/images/).
- **Team.** With `--team`, the workspace is in that team: it may be given the team's secrets and
  run under its policies, for as long as you are a member. Without it, it is in your personal
  team. A workspace of a project is in the project's team, and one made from a snapshot in the
  snapshot's. Either way only you log in to it, and the guests you let in with
  `spin workspace share`.
- **Network.** `--policy` names the policies it runs under. Without it, the workspace follows its
  project, its team and the installation. See [Network and egress](/concepts/network/).
- **GitHub.** `--github` is how much of your connected GitHub account its git, `gh` and agents have:
  `full`, `read` or `none`. One of no project has `none` unless you say. See [An agent in the workspace](/use/agent/).

## Resources

A workspace is made in [a **size**](<feature:Workspace sizes: a floor held, a ceiling grown to>): the cores (vCPUs) and memory it holds, the
ceiling it may grow to, and its free disk. An administrator defines the sizes and marks one as
the default. See [Installation settings](/admin/configuration/). An installation whose
configuration names none is given the release's three: Small, Standard (the default) and Large, and
[all three make Sealed workspaces](<feature:A size can boot shirudo, as the release's sizes do: its workspaces' kernels sealed to the installation's own keys and the egress seal loaded where their root cannot take it off; a create is refused while the installation has no shirudo bootstrap, which the control plane's start says naming the sizes it refuses, and placement keeps them to runners that hold one>),
so root in them cannot take off their [kernel protection](/security/kernel-protection/).
A size that holds less than 2 GB is refused: with less, the guest's own out-of-memory killer could
take the supervisor with it, and an editor's server needs room beside what runs in the workspace.

A size whose ceiling is its floor never grows. Otherwise a running workspace can **grow**:
[the runner lends it more CPU and memory, up to that ceiling, and takes them back](<feature:Cores and memory lent while the host has them, and taken back>).
[`spin workspace resize` gives it cores and memory of its own](<feature:A grant of cores and memory of its own, for a while>), between what
its size holds and its ceiling, kept until the next resize; `--to-size` gives them back. The disk
is the image's size plus the size's free space.

## States

<!-- The table is written by tools/refgen from the API's WorkspaceState, each row from its value's comment in spin's api/proto/spin/v1/common.proto: edit that, not the table. -->

| State | Meaning |
|---|---|
| `CREATING` | The workspace exists and has not run yet. |
| `STARTING` | A runner is preparing its disk and starting its machine. |
| `RUNNING` | Its machine is up. |
| `STOPPING` | Its machine is shutting down, and then what its disk wrote since its last commit is uploaded to the bucket. A stop stays here until the upload is done, and says why it is not; `spin workspace stop --force` does not wait for it. |
| `STOPPED` | Not running. Its disk is kept, and the next start boots from it. |
| `FAILED` | A start or a stop failed: `spin workspace status` says which part, and why. It stays so until it is started again. |
| `DELETED` | In the trash, with its disk, for the days the installation keeps it there (`workspace_trash_days`): `spin workspace undelete` brings it back, stopped. An installation that keeps no trash erases it at once. |
| `WAITING` | Wanted running, and no runner has room for it yet. On AWS, where runners scale to none, one is being started, and the workspace starts on it once it is up. |
| `QUARANTINED` | Held by a security administrator with `spin workspace quarantine`, or after its machine's guard refused what its guest attempted: it cannot start until a security administrator's `spin workspace unquarantine` releases it, and its disk is kept as it was. |
| `DEGRADED` | Its machine is up, and what was asked of it inside did not finish: its project's checkout, .spin.yaml or create tasks. Everything a running workspace allows is allowed; `spin workspace get` says what failed, and the next boot tries again. |

An administrator [quarantines a workspace](<feature:Quarantine, by an administrator>): it cannot start until they release it.
The installation holds one the same way when the guard in its machine refuses something tried inside it
([Kernel protection](/security/kernel-protection/)). Its owner asks for the release on the workspace's page
or with `spin workspace ask-release`, and reads the reason it is released with.
A runner tries a start three times before the workspace is `FAILED`. One that does not start again still
gives its files: `spin workspace clone` makes another workspace with its disk. `spin workspace status`, with `--details` for what each part of Spinbox says,
[tells why a workspace is not behaving](<feature:Why a workspace is not behaving: status, console, history>), and `spin workspace console` shows what its machine printed.

## Stop, suspend, delete

A workspace is [created, started, stopped and deleted](<feature:Create, start, stop and delete>) from the CLI, the dashboard and
the API.

- **Stop** shuts the machine down, cutting off a guest that does not finish in time, uploads what the disk wrote since its last commit, and keeps
  the disk. The next start boots from it. Stopping does not take a snapshot.
  `spin workspace stop --force` stops the machine without waiting for the guest, and waits only
  a short while for the upload: what is not in the bucket by then goes up from the runner after.
  It is also what ends a stop that did not finish. A workspace stopped this way is said to be
  *stopped*, and one whose memory is kept *suspended*.
- **Suspend** [keeps the running processes](<feature:Suspend with the processes where they are; a start resumes them>): the workspace's memory and disk are saved, and the
  next start resumes from that instant, on any runner that carries the same machine.
- **Delete** asks first, stops a workspace that runs, and puts it in [the trash](<feature:A trash: a deleted workspace stays whole, for its owner to undelete, until its days are up>), with its disk. `spin workspace trash` lists the
  trash, and `spin workspace undelete` takes one out, stopped, by the name it was deleted under, or
  by its id where the trash holds that name twice. Its snapshots stay with it while it is
  there, and go with it when its days are up; `spin workspace delete --permanently` erases it,
  and them, at once.

After an update that changed what protects a workspace, one that was running through it cannot be
suspended or moved, as neither would keep what it runs. It runs on, and its page and
`spin workspace status` say until when. One that was suspended starts from its disk where its memory can
no longer be used ([What an update does to it](/security/kernel-protection/#what-an-update-does-to-it)).

A workspace nobody uses is [suspended with its processes](<feature:Idle suspend, with a question before it that a keep answers>). So is one that [has run as long as the installation allows](<feature:A workspace that ran as long as the installation allows is suspended>),
once nobody has used it for 20 minutes. One still in use then runs on, for at most
`workspace_running_wait_minutes` more, and is suspended at the end of that wait whatever it is
doing. An administrator sets these times in the installation's
settings. Ten minutes before a suspension its owner is asked, on the workspace's page and in its
terminals; `spin workspace keep <workspace> 2h` answers. A start resumes a suspended workspace.

## What is inside

The machine boots the kernel Spinbox provides and a small init, `vminitd`, which hands over to the
image's own systemd. Nothing else of Spinbox's lives on the disk:

- **The supervisor**, a service that Spinbox mounts read-only at each start. It clones your
  dotfiles and talks to the runner over vsock, never over the network. It is the release's own
  and is updated at every start.
- **The VS Code server**, when the installation publishes one, mounted the same way. See
  [Editors and SSH](/use/editors/).

`/usr` is the image's, so `sudo apt install` works as it does anywhere. You are `spin`, with `sudo` and no
password, and your home is `/home/spin`. Your [agent](/use/agent/#one-user) and the desktop are the same
user.

A workspace that a release before this one made with a user for each of the three does not start any
more: its start, its snapshots and its clones are refused, saying to make it again. One that was running
when the installation was updated goes on until it is stopped, so take what you need off its disk first.

## When a runner is lost

If the runner a workspace was on disappears, the workspace keeps what reached the bucket and
loses what did not. It is moved without asking only when that gives up no more than the
installation allows, by default nothing: [When a runner is lost](/concepts/runners/#when-a-runner-is-lost)
says how, and how its owner moves it otherwise.
