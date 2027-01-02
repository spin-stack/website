---
title: Troubleshooting
metaTitle: "Troubleshooting an installation on AWS"
description: Where to look when an installation does not come up, a workspace waits for a runner, a start fails, or a workspace cannot reach something.
reads:
  - "spin-terraform-aws:outputs.tf@v20261227.01"
  - "spin-terraform-aws:modules/runners/main.tf@v20261227.01"
  - "spin:cmd/cli/cmd/status.go@v20270102.01"
  - "spin:docs/runbook.md@v20270102.01"
  - "spin:internal/controlplane/domain/autoscale/growth.go@v20270102.01"
---

## A machine does not come up

Each machine's group says `InService` when the machine is serving. What its boot said is kept in
CloudWatch, even for machines that are gone:

```bash
tofu output boot_log   # by role, the command that tails its machines' boot logs
aws autoscaling describe-scaling-activities --auto-scaling-group-name <group> --max-items 3
```

A machine refuses to start on a document that names another release than its image's. That
means the image and `spin_version` disagree: the images the module names are those of
`spin_version` unless `image_ids` names others.

## A shell on a machine

No machine runs SSH. The control plane's and the proxy's machines take a shell with Session
Manager, on the one in service. A runner takes no Session Manager shell: its image carries no
agent and its role grants none, so its serial console, its boot log and its metrics say what it
does, and one that fails is replaced. When a runner has to be looked at from inside, an
administrator opens [a recorded root shell on it](/admin/hosts/#a-root-shell-on-a-runner)
through the control plane.

```bash
aws autoscaling describe-auto-scaling-groups \
  --query "AutoScalingGroups[].[AutoScalingGroupName,join(',',Instances[?LifecycleState=='InService'].InstanceId)]" \
  --output text
aws ssm start-session --target <instance-id>
```

On a runner, when its metrics, logs and console have not answered:

```bash
spin admin runner list
spin admin shell open <runner-id> --reason "<why>" --incident
```

`--incident` opens it on the runner as it is, and the runner is retired once the shell ends:
[A root shell on a runner](/admin/hosts/#a-root-shell-on-a-runner).

Spin OS has the tools to look with — `tcpdump`, `strace`, `ss`, `nft`, `conntrack`, `dig`,
`bpftool`, `htop`, `iostat` — because nothing can be installed on a machine.

## The dashboard does not answer

- `dig +short app.<domain>` should answer with the proxy's address. If not, the domain's
  nameservers are not the zone's yet.
- The proxy gets its certificate a few minutes after DNS resolves. Port 80 must be reachable for
  Let's Encrypt.
- If you set `proxy_allowed_cidrs`, you must be on one of those networks.

## A workspace waits for a runner

A workspace is *Waiting to start* while no runner has room for it, and says why.

- **No runner is up.** The control plane has asked for one. The first runner takes a few
  minutes to boot and register.
- **The runner cannot start.** The account's spot vCPU quota is too low, or spot has no capacity
  for the types named. `describe-scaling-activities` on the runner class's group,
  `<name>-runners-<class>` (the default class's is the `runners_group` output), says which. See
  [Before you start](/aws/prerequisites/#room-for-runners).
- **Every runner takes no new workspace.** A runner that was cordoned or drained stays so until it is
  activated:

```bash
spin admin runner list
spin admin runner activate <runner-id>
```

- **The runners asked for did not join.** A runner that has not joined within 15 minutes is given
  up, and the control plane asks for another after a pause. Its boot log says why.
- **`max_runners` is reached**, and the runners are full. Right after an update, they may be of the release
  before, and then [an administrator chooses what makes room](/admin/hosts/#when-an-update-finds-no-room).
- **A runner lacks what each workspace needs of it.** An administrator sees which check fails on the
  runner's page.

## A workspace does not start, or misbehaves

```bash
spin workspace status <name>     # whether it works, why not and what to do; --details for each part
spin workspace console <name>    # what the machine printed while it booted
spin workspace history <name>    # every change of state, with the reason
```

A workspace that failed three times is `FAILED` until it is started again. The state names the
part that failed.

An administrator can follow one start from the request to the guest in **Admin → Traces**,
searching for `span_name:workspace.start`.

## A workspace cannot reach something

```bash
spin workspace egress <name>
```

It lists each site the workspace reached or was refused, and a refused row says what would let it
through. A destination refused by policy is fixed with a policy (`spin workspace policies set`), or by
allowing the one site (`spin workspace site allow`), not with the network. The rows are kept with the installation's logs, so a stopped workspace is answered
too.

When a program in the workspace is told "operation not permitted", or the workspace is held and nobody
put it there, its kernel may have refused a call:

```bash
spin workspace refusals <name>
```

`--details` adds which part refused it and the reason's name.
[Kernel protection](/security/kernel-protection/) says what each reason is, and who releases a held
workspace.

## A runner is wedged

Drain it if it holds workspaces you want kept, then
[replace its machine](/admin/hosts/#replacing-a-runners-machine-on-aws).
