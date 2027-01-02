---
title: Isolation
metaTitle: "Workspace isolation: the VM, confined QEMU and disks"
description: "What keeps a workspace from the runner, other workspaces and the cloud: the virtual machine, its confined QEMU, and how disk bytes are parsed."
reads:
  - "spin:docs/security/README.md@v20270102.01"
  - "spin:docs/network/README.md@v20270102.01"
---

## A virtual machine per workspace

Every workspace is a QEMU/KVM virtual machine with a kernel of its own. Workspaces share no kernel
with each other or with the runner. Code that takes root in a workspace, or its kernel, is still
inside a virtual machine.

The QEMU Spinbox ships is built for KVM only: it refuses to emulate.

## QEMU itself is confined

If a workspace escapes into its QEMU process, that process reaches almost nothing:

- It runs as a **user of its own**, not as the runner's user.
- It starts in a **network namespace with nothing in it**. It cannot open a connection to the
  runner, another workspace or the network.
- Its vsock is in `local` mode, so it cannot reach another machine's vsock. The guest answers
  only on a reserved vsock port, which only the runner binds. A machine's vsock number names its
  workspace only while that machine holds it, and a terminal or a port is opened only while the
  number still names the same workspace, so a number handed to the next machine does not carry
  the last one's sessions with it.
- It is born in a **cgroup** with `memory.max` and `pids.max`, set to what QEMU holds for its
  machine and each of its disks, and refused if one cannot be made.
- It has **a core-scheduling cookie of its own** for every thread, so its vCPUs never share a
  physical core's siblings with another machine's, where one could read what the other leaves in
  the core's caches.
- **Same-page merging is off** on the runner, so one machine cannot learn another's memory by
  timing page merges.
- Kernel modules for socket families nothing uses are never loaded.
- It gets **no environment**, and every message it sends on its control socket is bounded before
  it is decoded.

## The kernel inside is not the boundary

Root in a workspace owns its kernel, so nothing above rests on it. A person, their agent and the desktop
are one user there, with `sudo`, so no check inside tells one from another. What that kernel adds is
[kernel protection](/security/kernel-protection/): it refuses everyone control of Spinbox's own
supervisor and, in a workspace that is **Sealed**, changes to how its traffic leaves the machine.

In a [Sealed](/admin/operations/#kernel-protection) workspace both are signed with the installation's keys and
root cannot unload them. [The workspace's own TPM also signs what its kernel has loaded, after the boot as well as
at it](<feature:A shirudo workspace's kernel is checked after its boot, not only at it: its own TPM signs what it has loaded, for a nonce the control plane chose, and a workspace whose evidence is not of the seal payload and the config image root its installation expects has its agents stopped and is given no model credential>), and one whose answer is not what
the installation expects has its agents stopped. [Kernel protection](/security/kernel-protection/) lists
what each kind of workspace refuses.

## Untrusted bytes are parsed confined

A workspace's disk is bytes its tenant wrote as root. The runner never mounts or parses a guest's
filesystem:

- `qemu-img`, the one program on the runner that parses a workspace's disk images, runs with no
  capabilities, under **Landlock** limited to the files of that one operation, under **seccomp**
  with no sockets, in namespaces of its own.
- The launcher that hands a disk to QEMU reads only each image's header, to find its chain, and
  refuses an image that is not one of the disk's own.
- A **diff** between two snapshots runs in a separate virtual machine with no network, whose
  kernel is the only one that parses the tenant's filesystem. Its answer is checked and bounded
  before it is believed.
- Text a guest sends to the runner — console output, names, paths — is bounded in size, count and
  rate, and made valid, where it crosses.

## The network boundary

The workspace's network is enforced in nftables on the runner, in a namespace of its own, outside
the virtual machine, and what it always drops comes before any policy: the runner's own
addresses, private and link-local ones (the instance metadata service among them), and IPv6
([Always blocked](/concepts/network/#always-blocked)).

A workspace is never told the control plane's address or its CA. The programs Spinbox runs inside it
reach the control plane over vsock, through the runner.

## Where it depends on the kernel

Three of these protections need the runner's kernel to support them: vsock namespaces, core
scheduling and Landlock. A runner says what its kernel keeps when it registers, and a
production installation places no workspace on one that lacks any; only a development
installation starts machines anyway. See [Known gaps](/reference/security/known-gaps/).

## What this is, and isn't

Each line above is a mechanism with code and a test behind it, not a promise that nothing gets
through. A boundary is only as good as the last serious attempt to cross it, and the models that
run in workspaces keep getting better at finding doors. The open items are on
[Known gaps](/reference/security/known-gaps/).
