---
title: Jobs, workspaces, the bill and the store
metaTitle: "Spinbox administration: jobs, billing and the store"
description: What an administrator runs and reads beyond runners: the control plane's jobs, the bill, the store, kernel patches and other people's workspaces.
reads:
  - "spin:cmd/cli/cmd/admin_jobs.go@v20261213.02"
  - "spin:cmd/cli/cmd/admin_costs.go@v20261213.02"
  - "spin:cmd/cli/cmd/admin_storage.go@v20261213.02"
  - "spin:cmd/cli/cmd/admin_volume.go@v20261213.02"
  - "spin:internal/controlplane/server/middleware/admin_rpcs.go@v20261213.02"
  - "spin:cmd/cli/cmd/admin_upatch.go@v20261213.02"
---

These are the `spin admin` commands that are not about a runner's state. For drain, activate and
revoke, see [Operating runners](/admin/hosts/). A command that only reads is any
[instance role's](/admin/users/#administrators), and one that changes something is the operator's.

## Jobs

The control plane does periodic work as jobs. You can
[list the jobs and run one now](<feature:The control plane's jobs, and running one now>).

```bash
spin admin jobs list
spin admin jobs run <job>
```

The list says how often each job runs and how its last run went. `run` does not wait for the job:
read the list again to see how it went. A job that is already running is refused.

## The bill

`spin admin costs` shows
[the month's bill, its forecast and each workspace's share](<feature:The month's bill, its forecast, and what each workspace cost>).

```bash
spin admin costs
spin admin costs --month <yyyy-mm>
spin admin costs by workspace
spin admin costs by team
spin admin costs by owner
```

The first form starts with the standby: the installation's daily cost with nobody working,
estimated from the last billed day. Then the cloud's bill by service, what the month is forecast
to end at, and its budget. It is the bill as the control plane last read it, never the cloud
itself. The control plane reads only the costs that `bill_scope` names in the
[configuration file](/reference/configuration/file/): without a scope it reads none, and says so.
The AWS module sets it; AWS also shows a tag in the bill only once the account has made it a cost
allocation tag ([Reading the bill](/aws/cost/#reading-the-bill)).

`by` shares the month out. The runners are shared by the cores and memory each workspace held,
and the volumes' bucket by what its volumes kept. What nobody caused is said apart and never
spread: runner capacity nobody held, bytes no workspace keeps, and the platform's own cost by
role and service.

The same estimate reaches the people it concerns:
[a workspace's owner sees its cost this month and its rate on its page, a team's admins their
workspaces summed, and a project's admins its workspaces with its prebuilds' storage](<feature:A workspace's cost this month and its rate, as an estimate with its day, for its owner; a team's workspaces summed for its admins, and a project's with its prebuilds' storage for its admins>).

## The store

`spin admin storage` shows
[every volume in the store and whose it is, and removes what nothing needs](<feature:The store: every volume, whose it is, and taking out what nothing needs>).

```bash
spin admin storage list
spin admin storage explain <key>
spin admin storage untag-image <ref>
spin admin storage remove <volume-id>
```

`list` says whether each volume may be removed, as the `storage-gc` job last read the store.
`explain` says what a key copied from the bucket's console is, and whose.

`remove` takes out an image, an extension release, an unclaimed volume or an orphan, and destroys
its key. An image its ref still names is untagged first. A workspace's disk, the newest release
of an extension, and a release a workspace runs are refused.

## Kernel patches

An administrator
[loads a kernel patch into the installation's running shirudo workspaces, with a passkey and no
reboot](<feature:An administrator loads a kernel patch into the installation's running shirudo workspaces, with their passkey and no reboot: the installation signs an object of its own release onto its own append-only upatch tree, every shirudo workspace reads it from the installation's own registry, and the tree says per workspace what each did with each operation - applied, passed over, waiting, or stale where it stopped reporting>),
in **Admin → Upatch tree**. The installation signs an object of its own release onto its own
append-only upatch tree, and every shirudo workspace reads it from the installation's own registry.
[A patch the release does not carry is pulled from a publisher's registry](<feature:An administrator adds a kernel patch the release does not carry: they pin a publisher's registry by the certificates the publisher signs with, pull one version by its digests with their passkey, and the installation signs it again with its import key and serves it from its own tree, so no workspace reaches the publisher; a package another key signed, one that could act on a packet or a security decision, and a name the installation's own upatches hold are refused>),
pinned by the certificates its publisher signs with. The installation signs it again and serves it
from its own tree.

```bash
spin admin upatch list
spin admin upatch registry list
spin admin upatch registry packages <registry>
```

`list` says what each shirudo workspace reports it did with each operation: applied, passed over,
waiting, or stale where it stopped reporting. Each state is the workspace's own supervisor
speaking, and its root can report whatever it likes, so the list stops nothing. Appending an
operation, pinning a registry and pulling a version are done in the dashboard, with a passkey.

## A workspace that is not yours

An administrator can
[stop a workspace that is not theirs, move it off a runner that is gone, read where it has sent, and
list the disks runners refuse](<feature:An administrator stops a workspace that is not theirs, moves it off a lost host with a reason its owner reads on its history, reads where it sends, and lists the disks hosts refuse: each audited>).
Each is audited.

```bash
spin admin workspace stop <workspace-id> --reason "<why>"
spin admin workspace recover <workspace-id> --reason "<why>"
spin admin workspace egress <workspace-id> --reason "<why>"
spin admin volume refused
```

`stop` does what its owner's stop does; `--force` gives up what only its runner has rather than
publish it first. `recover` needs a reason, which its owner reads, with who asked, on the
workspace's history; run without `--accept-data-loss` it shows the work the old runner had not
published, and changes nothing. `refused` lists every disk its runner refuses to serve, why, and
whose workspace cannot run for it.

## What happened

[The timeline](<feature:A timeline: what happened to a workspace, a runner, a team, a project or the installation, by whom, in one read>),
in **Admin → Timeline**, reads what happened to a workspace, a runner, a team, a project or the
installation, and who did it, in one place.

## A workspace's bandwidth

An administrator
[changes a running workspace's bandwidth, and its open connections stay open](<feature:An administrator changes a running workspace's bandwidth, its connections open>).

```bash
spin workspace bandwidth <id> <mbps>    # megabits a second, each way; 0 lifts the limit
```

A stopped or suspended workspace takes the value at its next start. The limit bounds what a
workspace can cost in egress, so its owner may not raise it.
