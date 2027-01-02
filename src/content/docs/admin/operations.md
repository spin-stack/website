---
title: Jobs, workspaces, the bill and the store
metaTitle: "Spinbox administration: jobs, billing and the store"
description: "What an administrator runs beyond runners: health, jobs, the bill, the store, kernel protection and workspaces that are not theirs."
reads:
  - "spin:cmd/cli/cmd/admin_jobs.go@v20270102.01"
  - "spin:cmd/cli/cmd/admin_costs.go@v20270102.01"
  - "spin:cmd/cli/cmd/admin_storage.go@v20270102.01"
  - "spin:cmd/cli/cmd/admin_volume.go@v20270102.01"
  - "spin:internal/controlplane/server/middleware/admin_rpcs.go@v20270102.01"
  - "spin:cmd/cli/cmd/admin_kernel.go@v20270102.01"
  - "spin:cmd/cli/cmd/admin_kernel_policy.go@v20270102.01"
  - "spin:cmd/cli/cmd/admin_kernel_publisher.go@v20270102.01"
  - "spin:cmd/cli/cmd/admin_kernel_refusals.go@v20270102.01"
  - "spin:cmd/cli/cmd/workspace_egress.go@v20270102.01"
  - "spin:cmd/cli/cmd/workspace_upatch.go@v20270102.01"
---

These are the `spin admin` commands that are not about a runner's state. For cordon, drain, activate
and revoke, see [Operating runners](/admin/hosts/). A command that only reads is any
[instance role's](/admin/users/#administrators), and one that changes something is the
operator's, except under [Kernel protection](#kernel-protection), where it is the security admin's.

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

`list` also names the disks that the store has nothing of and only a runner may have. Removing one gives
up what is there, so it takes `--accept-data-loss`.

## Kernel protection

[Kernel protection](/security/kernel-protection/) is what a workspace's kernel refuses the programs
inside it. [Everything an administrator does about it is in one place](<feature:Kernel protection in one place: who is held and whose proof failed, all that a release is decided on, what is known of the kernel of every workspace, the kernel policies and their publishers>):
**Administration → Kernel protection** in the dashboard, and `spin admin kernel` in the CLI.

```bash
spin admin kernel status
spin admin kernel held
spin admin kernel held <workspace>
spin admin kernel coverage
```

`status` says what needs a security admin: each workspace that is held, and each whose kernel failed
its proof. `held` lists the held ones, and with the name of one says what its release is decided on.
`coverage` says what is known of the kernel of every workspace. A **Sealed** one proves its kernel
every few minutes. A **Plain** one cannot, and takes no kernel policy.

Every administrator reads all of it. Only a
[security admin](/admin/users/#administrators) releases a workspace or changes a kernel policy.

### What it refused

[Every refusal of the installation is one list](<feature:What the kernel protection of the workspaces' machines refused, across the installation: added up by workspace, reason, source or owner, those still held first with what releases them, each count of a workspace's whole boot, and each reading audited>),
added up by workspace, reason, source, owner or boot:

```bash
spin admin kernel refusals list
spin admin kernel refusals list --held --by workspace
```

Each reading is audited. An owner reads their own workspace's with
`spin workspace refusals`, which adds which part refused it and the reason's name with `--details`.

### Releasing a held workspace

What the guard refuses has the workspace stopped and held. A security admin releases it once they
know what it attempted, and gives a reason:

```bash
spin workspace unquarantine <workspace-id> --reason "<why>"
```

The workspace's owner reads the reason, and the audit log keeps it. The owner can ask for the
release, on the workspace's page or from the CLI, and the security admin reads what they say beside what
was refused:

```bash
spin workspace ask-release <workspace> --message "<what happened>"
```

Asking releases nothing. A second message replaces the first.

### Kernel policies

A **kernel policy** names more rules for a Sealed workspace's kernel. Each rule is an **upatch**, a
patch the kernel loads while it runs. A workspace loads those its policies name, and no other.
A [size](/concepts/workspaces/#resources) names the policies its new workspaces start with, and a new
installation has none until a security admin makes one.

```bash
spin admin kernel policy list
spin admin kernel policy set <policy> --rule <rule>
spin admin kernel policy delete <policy>
```

`set` makes a policy, or replaces all of its rules. `delete` takes only one that no size and no
workspace has. Both open Kernel protection in your browser with the change filled in, and nothing is
written until your passkey confirms it there.

A security admin
[gives a policy to a running workspace, with a passkey and no reboot](<feature:A security admin loads a kernel patch into a running shirudo workspace, with their passkey and no reboot: they attach an upatch policy, the installation signs the policy's upatches onto that workspace's own append-only upatch tree, the workspace reads its own tree and no other from the installation's registry, and a detach unloads them again and refuses them to that workspace for good>).
The installation signs the policy's upatches onto that workspace's own append-only tree, and the
workspace reads its own tree and no other from the installation's registry.

```bash
spin workspace upatches list <workspace>
spin workspace upatches attach <workspace> <policy>
spin workspace upatches detach <workspace> <policy>
```

A detach unloads the policy's upatches and refuses those builds to that workspace for good.

A workspace's owner reads which policies apply to it, what each stops and whether it is loaded: on
the workspace's page, in `spin workspace status` and with `spin workspace upatches list`. What a
policy itself refuses is not counted yet.

### Rules from a publisher

[A rule the release does not carry is pulled from a publisher's registry](<feature:A security admin adds a kernel patch the release does not carry: they pin a publisher's registry by the certificates the publisher signs with, pull one version by its digests with their passkey, and the installation signs it again with its key for that publisher and serves it from the trees of the workspaces whose policies name it, so no workspace reaches the publisher; a package another key signed, one that could act on a packet or grant what a security decision refuses, and a name the installation's own upatches hold are refused>),
pinned by the certificates its publisher signs with. The installation signs it again and serves it
itself, so no workspace reaches the publisher. A security admin adds a publisher and pulls a version
in the dashboard, with a passkey. The CLI lists them:

```bash
spin admin kernel publisher list
spin admin kernel publisher packages <publisher>
spin admin kernel publisher packages <publisher> --all-versions
```

### What an upatch recorded

Some upatches record what the kernel of a workspace did.
[An installation administrator reads those records, and the workspace's root cannot](<feature:What a workspace's kernel recorded through a confidential upatch, which its own root cannot read: an installation administrator reads it with whose word each interval is, whether it still arrives, what is missing from it and for how long it was unobserved against a margin that stops nothing yet, and nobody else learns there is any>):

```bash
spin admin workspace records <workspace-id> --reason "<why>"
```

Each reading is audited. A record is certified by the workspace's TPM a few minutes after it arrives,
and until then root in the workspace could have written it.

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

## What left the installation

[How much all the workspaces sent and received](<feature:How much all the installation's workspaces sent and received, by site and by day, for its administrators and auditors, with no workspace, person or path>)
is added up by site or by day, and names no workspace and no person:

```bash
spin admin workspace egress --by site --since 24h
spin admin workspace egress --by day
```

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
