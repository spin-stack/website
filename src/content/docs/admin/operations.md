---
title: Jobs, workspaces, the bill and the store
metaTitle: "Spinbox administration: jobs, billing and the store"
description: "What an administrator runs beyond runners: health, jobs, the bill, the store, kernel patches and workspaces that are not theirs."
reads:
  - "spin:cmd/cli/cmd/admin_jobs.go@v20261227.01"
  - "spin:cmd/cli/cmd/admin_costs.go@v20261227.01"
  - "spin:cmd/cli/cmd/admin_storage.go@v20261227.01"
  - "spin:cmd/cli/cmd/admin_volume.go@v20261227.01"
  - "spin:internal/controlplane/server/middleware/admin_rpcs.go@v20261227.01"
  - "spin:cmd/cli/cmd/admin_upatch.go@v20261227.01"
---

These are the `spin admin` commands that are not about a runner's state. For drain, activate and
revoke, see [Operating runners](/admin/hosts/). A command that only reads is any
[instance role's](/admin/users/#administrators), and one that changes something is the operator's.

## Whether the installation is well

```bash
spin admin health
```

The answer is one sentence for the installation, then each part, with why it is degraded or failed.
It exits non-zero when a part has failed, so a script can run it. Beside the database, the jobs and
the runners, it counts the workspaces held because their machine's guard refused something, and
those that do not prove their kernel.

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

The first form is the cloud's bill by service, what the month is forecast
to end at, and its budget. It is the bill as the control plane last read it, never the cloud
itself. The control plane reads only the costs that `bill_scope` names in the
[configuration file](/reference/configuration/file/): without a scope it reads none, and says so.
The AWS module sets it; AWS also shows a tag in the bill only once the account has made it a cost
allocation tag ([Reading the bill](/aws/cost/#reading-the-bill)).

`by` shares the month out. It starts with the standby: the installation's daily cost with nobody
working, estimated from the last billed day. The runners are shared by the cores and memory each workspace held,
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

`list` says whether each volume may be removed, as the `storage-gc` job last read the store, and
marks an image this release refuses, with why ([Images](/concepts/images/#images-an-administrator-publishes)).
`explain` says what a key copied from the bucket's console is, and whose.

`remove` takes out an image, an extension release, an unclaimed volume or an orphan, and destroys
its key. An image its ref still names is untagged first. A workspace's disk, the newest release
of an extension, and a release a workspace runs are refused.

## Kernel patches

A shirudo workspace loads the kernel patches, or **upatches**, that its **upatch policies** name,
and no other. An administrator
[attaches a policy to a running workspace, with a passkey and no
reboot](<feature:An administrator loads a kernel patch into a running shirudo workspace, with their passkey and no reboot: they attach an upatch policy, the installation signs the policy's upatches onto that workspace's own append-only upatch tree, the workspace reads its own tree and no other from the installation's registry, and a detach unloads them again and refuses them to that workspace for good>).
The installation signs the policy's upatches onto that workspace's own append-only tree, and the
workspace reads its own tree and no other from the installation's registry.

```bash
spin workspace upatches list <workspace>
spin workspace upatches attach <workspace> <policy>
spin workspace upatches detach <workspace> <policy>
```

`list` says each upatch against what the workspace reports of it: loaded, unloaded, waiting for
its next sync, or not known while it does not report. A detach unloads the policy's upatches and
refuses those builds to that workspace for good.

The policies are made in **Admin → Upatches**, and a [size](/concepts/workspaces/#resources) names
the ones its workspaces start with. A fresh installation's workspaces load no upatch until an
administrator says so.

[A patch the release does not carry is pulled from a publisher's registry](<feature:An administrator adds a kernel patch the release does not carry: they pin a publisher's registry by the certificates the publisher signs with, pull one version by its digests with their passkey, and the installation signs it again with its key for that publisher and serves it from the trees of the workspaces whose policies name it, so no workspace reaches the publisher; a package another key signed, one that could act on a packet or grant what a security decision refuses, and a name the installation's own upatches hold are refused>),
pinned by the certificates its publisher signs with. The installation signs it again and serves it
itself, so no workspace reaches the publisher. Pinning a registry and pulling a version are done in
the dashboard, with a passkey.

```bash
spin admin upatch registry list
spin admin upatch registry packages <registry>
spin admin upatch registry packages <registry> --all-versions
```

Some upatches record what the kernel of a workspace did.
[An installation administrator reads those records, and the workspace's root cannot](<feature:What a workspace's kernel recorded through a confidential upatch, which its own root cannot read: an installation administrator reads it with whose word each interval is, whether it still arrives, what is missing from it and for how long it was unobserved against a margin that stops nothing yet, and nobody else learns there is any>):

```bash
spin admin workspace records <workspace-id> --reason "<why>"
```

Each reading is audited. A record is certified by the workspace's TPM a few minutes after it arrives,
and until then root in the workspace could have written it.

## What kernel protection refused

[Kernel protection](/security/kernel-protection/) is what a workspace's kernel refuses the programs inside it.
[Every refusal of the installation is one list](<feature:What the kernel protection of the workspaces' machines refused, across the installation: added up by workspace, reason, source or owner, those still held first with what releases them, each count of a workspace's whole boot, and each reading audited>),
added up by workspace, reason, source or owner:

```bash
spin admin refusals list --held --by workspace
spin workspace unquarantine <workspace-id>
```

What the guard refuses has the workspace held in quarantine. The list ends with the command that
releases each one still held, which a security admin runs once they know what it attempted. Each
reading is audited.

## A workspace that is not yours

An administrator can
[stop a workspace that is not theirs, move it off a runner that is gone, read where it has sent, and
list the disks runners refuse](<feature:An administrator stops a workspace that is not theirs, moves it off a lost host with a reason its owner reads on its history, reads where it sends, and lists the disks hosts refuse: each audited>).
Each is audited.

```bash
spin admin workspace stop <workspace-id> --reason "<why>"
spin admin workspace recover <workspace-id> --reason "<why>"
spin admin workspace egress <workspace-id> --refused --reason "<why>"
spin admin volume refused
```

`stop` does what its owner's stop does; `--force` gives up what only its runner has rather than
publish it first. `recover` needs a reason, which its owner reads, with who asked, on the
workspace's history; run without `--accept-data-loss` it shows the work the old runner had not
published, and changes nothing. `egress` adds up what the workspace connected to and was refused, by
site. It leaves out what was asked of each: the method, the path and the status. `refused` lists every disk its runner refuses to serve, why, and
whose workspace cannot run for it.

## What happened

[The timeline](<feature:A timeline: what happened to a workspace, a runner, a team, a project or the installation, by whom, in one read>),
in **Admin → Timeline**, reads what happened to a workspace, a runner, a team, a project or the
installation, and who did it, in one place.

## A workspace's bandwidth

An administrator
[changes a running workspace's bandwidth, and its open connections stay open](<feature:An administrator changes a running workspace's bandwidth, its connections open>).

```bash
spin workspace bandwidth <id> <mbps>    # megabits a second it may send; 0 lifts the limit
```

A stopped or suspended workspace takes the value at its next start. The limit bounds what a
workspace can cost in egress, so its owner may not raise it. What a workspace receives is held to
1000 megabits a second, or to the limit where that is more.
