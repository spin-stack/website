---
title: Observability
metaTitle: "Observability: logs, traces and metrics"
description: The logs, traces and metrics an installation keeps about itself and its workspaces, where they are kept, how long, and how administrators read them.
reads:
  - "spin:internal/metricstore/metricstore.go@v20270102.01"
  - "spin:internal/controlplane/app/stores.go@v20270102.01"
  - "spin:internal/metricstore/profile.go@v20270102.01"
  - "spin:internal/db/queries/installation_events.sql@v20270102.01"
  - "spin:internal/controlplane/notify/installation.go@v20270102.01"
  - "spin-terraform-aws:modules/controlplane/telemetry.tf@v20261227.01"
  - "spin-terraform-aws:modules/controlplane/logging.tf@v20261227.01"
---

An installation keeps its own logs, traces and metrics. Nothing is sent outside it, and there is
no third-party service or token to hold.

## Where they are kept

Every component sends OpenTelemetry to one collector, Grafana Alloy, on the control plane's
machine. Alloy keeps:

- **Logs and traces** in [Quickwit](https://quickwit.io),
- **Metrics** in [VictoriaMetrics](https://victoriametrics.com),

both on the control plane's machine, listening only on loopback, with their data in the logs
bucket. The metric store is backed up to the bucket every fifteen minutes and when the machine
stops, so a machine replaced by an update takes nothing with it.

An installation whose file names an Amazon Managed Service for Prometheus workspace
(`metrics_store_endpoint` and `metrics_store_region`) keeps its metrics there instead: Alloy writes
to it, Grafana reads it through the control plane, each request signed with the machine's role,
and VictoriaMetrics does not run. The AWS module names none.

| What | Kept for |
|---|---|
| The installation's logs | 30 days |
| Workspaces' console logs | 7 days, when collected |
| Traces | 7 days |
| Metrics | 30 days |

Retention and [whether workspaces' console output is collected](<feature:A workspace's journal and console are collected as the installation's policy says>) are
[installation settings](/admin/configuration/).

## Reading them

| Where | What |
|---|---|
| **Admin → Logs** | [Search the control plane's, the proxy's and the runners' logs](<feature:Platform logs, workspace logs and traces, searched in the product>) |
| **Admin → Traces** | Find a trace, such as one workspace's start from the request to the guest (`span_name:workspace.start`) |
| **Admin → Metrics** | [Grafana, over the metric store, inside the dashboard](<feature:Metrics, with Grafana on the control plane>) |
| A workspace's **Logs** tab | What its machine printed |
| A workspace's **Traffic** tab | Where it sent its traffic, and what was refused. The rows are kept with the installation's logs |
| `spin admin logs` | The same search as Admin → Logs, from the CLI |
| `spin workspace logs <name>` | A workspace's console, from the CLI |
| `spin workspace egress <name>` | The same rows as its Traffic tab, from the CLI |

Grafana is served to administrators alone, through the control plane, which signs each request.
Grafana has no accounts and no password of its own.

```bash
spin admin logs 'severity_text:error' --since 24h
spin admin logs 'service_name:runner AND body.message:"no host"' --limit 20
```

The query language is Quickwit's.

## What is kept

**Admin → Settings → Telemetry** decides which traces and metrics are kept:

- every trace that failed anywhere,
- every trace slower than a threshold,
- a percentage of the rest,
- and metrics dropped by name.

Alloy reads the policy every thirty seconds and decides at the end of each trace. The same page
shows what the collector kept, and failed to, over its last minute. Metrics are pushed every
minute.

## Alerts, and what is outside

- **No pager.** Alert rules fire in the installation's Grafana, whose one contact point is the
  control plane: it records each firing and resolution once, and emails every
  [operator](/admin/users/#administrators) who has not turned that kind off, with the rule and its
  runbook. An alert is an email, nothing louder. A workspace's owner is emailed when it waits for them.
- **Kernel protection writes to administrators too.** A security admin is emailed when a workspace is
  held for what its kernel refused, since a security admin [releases
  it](/admin/operations/#releasing-a-held-workspace). Operators and security admins
  are emailed when a workspace's kernel stops proving what it has loaded
  ([Kernel protection](/security/kernel-protection/)).
- **An update that waits for an administrator.** Operators are emailed when a runner class has no place
  for a runner of the new release ([When an update finds no
  room](/admin/hosts/#when-an-update-finds-no-room)).
- The collector accepts OpenTelemetry from whatever its security group lets in: the proxy and the
  runners.
- AWS keeps its own records outside the installation: the VPC flow log and every machine's boot
  log, in CloudWatch.
