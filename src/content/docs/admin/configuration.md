---
title: Installation settings
metaTitle: "Installation settings: the file and the dashboard"
description: "How an installation is configured: the file that seeds it, the dashboard that edits it, and how a changed file becomes a proposal."
reads:
  - "spin:configs/spin-example.yaml@v20270102.01"
  - "spin:internal/controlplane/installconfig/apply.go@v20270102.01"
  - "spin:internal/controlplane/settings/registry.go@v20270102.01"
---

An installation's settings live in its database, and an administrator edits all of them in the
dashboard. A **config file** is where they start.

## The config file seeds

On AWS, the file is `installation_config` in Terraform:

```hcl
module "spin" {
  # ...
  installation_config = file("installation.yaml")
}
```

When the control plane starts, [it creates each item of the file that the installation does not
have yet](<feature:Installation settings seeded from a file; a change in the file is a proposal to apply or dismiss>): a setting, a size, a network policy, a runner class. From then on, the dashboard is where they change.

When the file later says something different about an item, the control plane does **not** write
over what an administrator decided. It records the difference as a **proposal**, and the dashboard
shows it with **Apply** and **Dismiss**. An item the file stops declaring becomes a proposal to
delete it; nothing is removed without an administrator deciding. A dismissed proposal stays
hidden until the file changes again.

This is how a new release's defaults reach an installation that already runs: as proposals, not
as surprises.

A few settings start one way on a new installation and another on one that already has people in it,
which keeps what it has:

| Setting | A new installation | One with people that never set it |
|---|---|---|
| `default_network_policies` | `common-sites`, `agent-github` and `models` ([Network](/concepts/network/#what-a-new-installation-starts-with)) | `offline` |
| `agent_default_runtime_mode` | `auto` | `auto-accept-edits` |
| `prebuild_retire_unused_days` | 30 | 0, which retires none |

A **kernel policy**, more rules for a Sealed workspace's kernel, is never written by the file alone.
A start makes a policy the installation lacks with no rule in it, and what it loads is a proposal
a security admin applies with their passkey ([Kernel policies](/admin/operations/#kernel-policies)).

Check a file before you apply it:

```bash
controlplane config check installation.yaml
```

The whole file, with the comment on every field, is in the
[config file reference](/reference/configuration/file/).

## What it holds

The installation's settings, who may register, the sizes a workspace may be created with, the
network policies it may run under, the kernel policies its kernel may load, and the runner classes,
the kinds of runner. Each block, with every field and its default, is in the
[config file reference](/reference/configuration/file/), written from the example file the
control plane's own test reads.

On AWS the module adds what it knows itself: the domain, which machines join as runners, and the
autoscaling settings.

## Changing a setting

Every setting has one definition, and the file, the dashboard and the terminal all read it.
[`spin admin settings get` lists every setting as it is in force, with where it is changed, and
`spin admin settings set` changes one](<feature:Every installation setting read and changed from the terminal, by the definitions the dashboard and the file use>):

```bash
spin admin settings get
spin admin settings set session_duration_hours 72
```

Most settings can be seeded by the file too. A few are the file's alone, such as the base domain,
and a few have a page of their own that checks them before they are written, such as the object
store and the mail server. Who changes a setting follows its section: a security, registration or
network setting is a security admin's, and the rest an operator's
([Administrators](/admin/users/#administrators)). Among the ones an administrator changes:

- **Session length**: seven days by default, at most fourteen.
- **Sharing**: whether workspaces may be shared, and a snapshot with its team (on by default). A
  second setting says whether a published port may be reached by anybody with its address (off by
  default).
- **Rate limits** on login and on the API.
- **Audit log**: how many days it keeps an entry.
- **How long a workspace runs**: when an unused one is suspended (60 minutes), its longest run
  (`workspace_max_running_minutes`, 12 hours), and how much longer one in use may go on past that
  (`workspace_running_wait_minutes`, 12 hours more). See [Workspaces](/concepts/workspaces/).
- **Telemetry**: which traces and metrics are kept. See [Observability](/admin/observability/).
- **A root shell on a runner**: whether another administrator approves each one, and how long it
  may stay open. See [A root shell on a runner](/admin/hosts/#a-root-shell-on-a-runner).

Login providers, GitHub and OIDC, are not settings: they are in **Admin → Security**. See
[Users and teams](/admin/users/).
