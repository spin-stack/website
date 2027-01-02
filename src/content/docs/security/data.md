---
title: Data and encryption
metaTitle: "Data and encryption: keys, snapshots and deletes"
description: How disks, memory snapshots and the installation's secrets are encrypted, where each key lives, and what each kind of delete destroys.
reads:
  - "spin:docs/security/README.md@v20270102.01"
  - "spin:docs/storage/README.md@v20270102.01"
  - "spin-terraform-aws:modules/controlplane/attested_key.tf@v20261227.01"
  - "spin-terraform-aws:modules/controlplane/secrets.tf@v20261227.01"
---

## Disks

Every workspace's disk is a chain of layers, and every layer is encrypted before it leaves the
runner:

- Each layer is compressed, then sealed with **AES-256-GCM** under a key derived for it from its
  volume's **data key** (DEK), in 64 KiB frames, each with a nonce derived from the volume, the layer and the frame's
  position.
- Every volume has a DEK of its own, a clone too. On AWS each is a KMS data key, wrapped under a
  KMS key the installation keeps for volumes.
- A [Sealed](/admin/operations/#kernel-protection) workspace has a TPM of its own; its state is sealed the same way, under
  its volume's key, and published with each commit of its disk.
- The bucket also encrypts every object at rest (SSE-S3).

**The control plane never sees a DEK.** It makes each one without its plaintext, and grants a
runner the wrapped key with a session that decrypts only that volume's owner's keys, and only
answered to a NitroTPM attestation document whose measurements are the runner's image's. No
other role in the account decrypts them, the control plane's included. That holds against someone
who reads the database or the bucket; a control plane running other code could still grant a key to
a workspace of its own on an attested runner, as
[What this does not protect](/reference/security/known-gaps/#what-this-does-not-protect) says.

## Memory snapshots

A snapshot with memory holds the machine's whole RAM. It is sealed under **a key of its own**,
made for that one snapshot and kept only in the database row that describes it. Deleting the
memory deletes the row, and with it the only copy of the key: from that moment nothing can read
the memory, including older versions of the object that Object Lock still keeps.

Memory is never shared. A snapshot
[shared with a person of its team, or with the whole team](<feature:Share a snapshot with a person of its team or with the whole team, and create a workspace from it>),
hands over the disk only, and a memory restore is only allowed on a snapshot of the workspace asking for it.

## Clones and deletes

A clone reads its parent's layers, opened with the parent's key, and writes its own under a key of
its own. So a volume with clones cannot be deleted while they read it. Deleting a workspace's
volume destroys its key once the versions of its descriptor expire, and with it every layer it
wrote. A snapshot's memory has a key of its own (above), destroyed at once.

## The installation's secrets

| Secret | Where it is kept | Sealed with |
|---|---|---|
| The KEK | The database | The installation's encryption key, with its own name as context |
| The first administrator's password, the object store credential | The database | The same |
| Each workspace's SSH certificate authority, identity providers' client secrets | The database | AES-256-GCM, bound to the row's id, in a versioned key ring |
| Sessions, API keys, runner tokens | The database | Stored only as a hash |
| The encryption key itself | Nowhere | Derived at every start from a KMS key, which answers only a control plane that proves the image it booted |

The database alone opens none of them, and no apply ever makes or sees the encryption key. The
install writes one secret to Parameter Store, the CA's key, which only the control plane's role reads.
It is in OpenTofu's state on purpose, which is why the state is encrypted with KMS. The first
administrator's one-time password is made by the control plane at its first start, is kept nowhere but
the database, and opens nothing after the first login replaces it.

## In transit

- Browsers and the CLI reach the proxy over **TLS** with Let's Encrypt certificates.
- The proxy and the runners reach the control plane over TLS under **the installation's own CA**.
- The control plane reaches its database on its own machine's loopback, with a password derived
  from the installation's key, so nothing stores it. It reaches a cluster outside its machine over TLS
  under the region's RDS CA, with the password RDS keeps in Secrets Manager.
- SSH is end to end between your client and the workspace: the relay carries bytes it cannot
  read.
- A port published with `--https` is the one exception: the proxy speaks TLS to the workspace without
  checking its certificate.

## Integrity

A volume's history is a chain of manifests, each naming its parent by digest, anchored in digests
only the control plane writes to the database. A runner checks every layer it reads against them,
so a layer replaced in the bucket is refused. An image's layers are also measured with fs-verity
on the runner's disk, and the kernel verifies every block read from them. What this does not cover
is on [Known gaps](/reference/security/known-gaps/).

## Who can read the bucket

- The control plane, through its role, which cannot lift Object Lock, bypass a retention or
  rewrite the bucket's policy.
- Each runner, with credentials the control plane mints for fifteen minutes and narrows to the volumes
  placed on it and what they descend from.
- Object requests are refused from anywhere but the VPC's gateway endpoint, so a runner's
  credentials copied off the machine open nothing.
