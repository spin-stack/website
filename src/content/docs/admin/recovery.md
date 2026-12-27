---
title: Backups and recovery
metaTitle: "Backups and recovery of an installation"
description: What an installation's durable state is, how each part is backed up, and what can be recovered after losing a runner, a machine, or the database.
reads:
  - "spin:internal/pgserver/server.go@v20261227.01"
  - "spin:cmd/controlplane/cmd/databasecmd.go@v20261227.01"
  - "spin:internal/controlplane/runbooks/content/database-restore.md@v20261227.01"
  - "spin-terraform-aws:modules/controlplane/database_bucket.tf@v20261225.01"
  - "spin-terraform-aws:modules/controlplane/attested_key.tf@v20261225.01"
  - "spin-terraform-aws:modules/controlplane/bucket.tf@v20261225.01"
---

An installation's durable state is in three places:

| State | Where | How it is protected |
|---|---|---|
| Users, teams, workspaces, snapshots, settings, secrets | PostgreSQL on the control plane's machine, archived to the database's bucket | A base backup every day and each WAL segment within five minutes, sealed under the installation's key; the bucket under Object Lock for [`database_lock_days`](/reference/terraform/controlplane/#database_lock_days) |
| Every workspace's disk and snapshots | The volumes bucket | Versioning, and Object Lock for [`object_lock_days`](/reference/terraform/controlplane/#object_lock_days) |
| The key that opens the installation's secrets | Nowhere: derived at every start from a KMS key | KMS answers only a control plane that proves the image it booted; never in the Terraform state |

That is the database the control plane runs on its own machine, the module's default. With
[`database_mode`](/reference/terraform/root/#database_mode) `aurora` or `existing`, the database is a
PostgreSQL cluster outside it: its backups and its failover are the cluster's, seven days of backups on
the one the module makes, and nothing on this page about the archive applies. A change of mode is a
new, empty database.

The control plane's and the proxy's machines hold nothing that cannot be rebuilt. The proxy's
certificates are kept in a bucket of their own, and the metric store is backed up to the logs
bucket.

**The encryption key is the installation**, and the KMS key it is derived from is the
encryption key. Without it, nothing in the database's archive or its secrets can be opened, and
neither can any volume's key. Nothing in the module makes a new one, and the KMS key refuses to
be destroyed by a plan.

## Losing a runner

What the runner had not uploaded is lost. Every workspace can be moved to another runner by its
owner (`spin workspace recover`), or automatically if the installation allows it. See
[Runners](/concepts/runners/#when-a-runner-is-lost).

## Losing the control plane's or the proxy's machine

Its autoscaling group starts another. The new one starts from the same release and the same
document, and takes over. Workspaces keep running.

The control plane's machine carries the database, so the new machine restores it before it
serves: the newest base backup in the archive, then every WAL segment after it. What the old
machine wrote in its last five minutes and had not archived is lost with it. An archive that does not
open under the installation's key is refused, and the control plane does not start on it.

A release replaces the machine the same way, without the loss: the old machine stops writing,
archives its last segment and lets go, and the new one restores to that point.

## Losing the archive

A delete or an overwrite in the database's bucket is a version that Object Lock holds for
`database_lock_days`. Older base backups are pruned as new ones are taken, so a restore starts
from a recent one.

## Going back to an older release

A release older than the one that last started the database refuses to start on it, and no update
goes back. Going back past a schema change is a restore of the database to a time before the newer
release first started it, done by hand on the control plane's machine, in a shell through Session
Manager:

```bash
sudo spin-database bases
sudo systemctl stop spin-controlplane.service spin-postgres.service
sudo spin-database restore --to 2026-11-12T09:30:00Z
sudo systemctl start spin-postgres.service spin-controlplane.service
```

`bases` lists the archive's base backups and how far its WAL goes, which is what a restore can
reach. `restore` lays the newest base backup taken before `--to` and replays up to that time and
no further. Everything the database recorded after it is left out: workspaces created, snapshots
taken, people added. What the runners uploaded after it stays in the bucket, which the restored
database no longer names.

## What is not backed up

- The runners' local disks: they are a cache, and whatever was not uploaded yet.
