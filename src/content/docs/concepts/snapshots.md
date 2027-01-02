---
title: Snapshots and rollback
metaTitle: "Snapshots and rollback: memory, diff and clone"
description: Disk and memory snapshots, restoring a workspace, diffing two snapshots, cloning, and sharing a snapshot with others.
reads:
  - "spin:cmd/cli/cmd/snapshot.go@v20270102.01"
  - "spin:cmd/cli/cmd/snapshot_share.go@v20270102.01"
  - "spin:docs/storage/README.md@v20270102.01"
---

A snapshot is a point in a workspace's life that you can come back to. It is read-only and
lives in the installation's bucket, so it does not depend on any runner.

## Taking one

```bash
spin snapshot create api --note "before the migration"
spin snapshot create api --with-memory
```

Both are built features with the tests that prove them: [disk snapshots](<feature:Snapshots of a running workspace's disk>) and [snapshots with memory](<feature:Snapshots with memory, resumed with their processes>).

A running workspace is first asked to write what it
holds in memory to its disk; then the runner seals the disk and uploads what changed since the last
snapshot. It is usable once it is *published*, which `spin snapshot create` waits for unless
`--no-wait`.

A stopped or a failed workspace can be snapshotted too, and the command says how much of its disk the
snapshot holds. It is refused while the runner that has the newest writes cannot upload them;
`--from-published` takes what is in the bucket instead.

- **Disk only** (the default): the files, as the workspace had just saved them. A workspace that
  does not answer in time is snapshotted anyway, as a power cut would leave its disk.
- **With memory** (`--with-memory`): the disk and the machine's memory together. The guest
  pauses for a few tens of milliseconds. Resuming it brings back every process as it was.

The memory of a snapshot is encrypted with a key of its own. Deleting the memory destroys that
key, so nothing can read it again, even from an older version of the object in the bucket.

## Going back

```bash
spin workspace stop api
spin workspace restore api <snapshot-id>        # the disk only; the workspace must be stopped or failed
spin workspace restore api <snapshot-id> --with-memory   # the whole machine; may be running
spin workspace restore api                      # back to what it was created from
```

- A **disk restore** puts the disk back to the snapshot. The workspace keeps its name, keys,
  ports and resources. Everything it wrote after the snapshot is given up. The snapshots taken
  on the disk it had are kept, so restoring to one of those undoes the restore, but what it
  wrote after the last of them is lost. Take a snapshot before you restore if you may want
  that back.
- A **memory restore** puts the whole machine back to the instant of the snapshot. It works on
  a stopped workspace, and on a running one, which is put back where it runs. It too gives up
  what the workspace wrote after the snapshot.
- A **restore with no snapshot** goes back to the image or snapshot the workspace was created
  from. Nothing is uploaded or downloaded, so it is the fastest way back.

## Seeing what changed

```bash
spin snapshot diff <later-id> --from <earlier-id>
spin snapshot diff <snapshot-id>                       # since the workspace was created
spin snapshot diff <later-id> --from <earlier-id> --under /srv/app
```

A snapshot goes by its id alone, which `spin snapshot list api` shows.

The diff lists every file added (`A`), removed (`D`), modified (`M`) or that changed type (`T`).
It runs in a machine of its own with no network, so the workspace can be stopped, and nothing
it left on its disk runs.

[A diff does not see everything](/overview/limitations/#workspaces): root in the guest can hide a
change from it, and it does not compare extended attributes.

`--under` starts the comparison at one directory. Use it: a diff covers the whole root
filesystem, and one package install changes tens of thousands of files.

## Starting from a snapshot

Any published snapshot you can see is a starting point for a new workspace, in the snapshot's
team, and of its project where it has one:

```bash
spin workspace create retry --from <snapshot-id>
```

The new workspace is a clone: it reads through the snapshot's layers and writes only its own.
This is how you run the same starting state many times, for an agent's attempts or a test's.

## Sharing

[A snapshot can be shared with a person of its team, or with the whole team](<feature:Share a snapshot with a person of its team or with the whole team, and create a workspace from it>).
A person is named by the email they log in with or by their user id:

```bash
spin snapshot share <snapshot-id> alice@example.com
spin snapshot share <snapshot-id> --team
spin snapshot shares <snapshot-id>        # the people it is shared with
spin snapshot unshare <snapshot-id> alice@example.com
spin snapshot unshare <snapshot-id> --team
spin snapshot shared                      # snapshots shared with you
```

A snapshot is used in its team and nowhere else: somebody outside it is added to the team first.
Nobody else is in your personal team, so a snapshot of it is shared once its project is moved to a
team ([Projects](/concepts/projects/#a-projects-team)). A share with somebody who leaves the team
stops working, and works again if they come back: `spin snapshot shares` says whether each is in
force. Unsharing with the team keeps the people it is shared with by name.

Sharing hands over the **whole disk**, including anything left on it, such as
`/home/spin/.ssh/authorized_keys` or a token in a dotfile. Before a snapshot is shared, Spinbox scans it
for credentials, and [refuses the share until you acknowledge what it found](<feature:What looks like a credential is found before a share, and the share refused unless acknowledged>)
(`--acknowledge-findings`). **Memory is never shared**: a shared snapshot gives the disk alone.

When someone creates a workspace from a snapshot you shared, the first boot removes your
identity from it: SSH keys, shell history and credentials.

An administrator decides whether sharing is allowed at all.

## Deleting

```bash
spin snapshot delete <snapshot-id>
```

It asks first, and says which workspace the snapshot is of.

A snapshot's layers are kept while a workspace created from it still reads them. Deleting a
snapshot's memory destroys its key at once. See [Data and encryption](/security/data/) for what
each delete removes, and when.
