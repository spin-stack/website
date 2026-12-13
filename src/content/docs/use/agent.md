---
title: An agent UI in a workspace
metaTitle: "An agent UI in a workspace with T3 Code"
description: Open T3 Code in a workspace, see what credential its agent uses and what it reaches, where its chats live and how it drives other workspaces.
reads:
  - "spin:cmd/cli/cmd/agent.go@v20261213.02"
  - "spin:cmd/cli/cmd/agent_home.go@v20261213.02"
  - "spin:cmd/cli/cmd/workspace_threads.go@v20261213.02"
  - "spin:cmd/cli/cmd/workload.go@v20261213.02"
  - "spin:cmd/cli/cmd/task.go@v20261213.02"
  - "spin:cmd/cli/cmd/team_agent_policy.go@v20261213.02"
---

A workspace can run an agent UI of its own. [T3 Code runs in the workspace as its agent
user](<feature:An agent UI: T3 Code in a workspace as its agent user, over the owner's SSH session - from `spin agent` on the person's computer, or in the dashboard's Agents, one client with every workspace of the person's as an environment, carried over a passkey's session>),
`spin-agent-t3`, and drives Claude Code and Codex from a browser: threads, checkpoints, and
switching between them. It is built and tested, and it is also the part of Spinbox with the least
day-to-day use so far.

## Open it

```bash
spin agent <workspace>
spin agent <workspace> <path> --start
```

The server listens on the workspace's loopback alone. Your own SSH session forwards it to your
computer, and the command prints a link that pairs your browser with it. `--port` picks the
local port. Ctrl-C ends the forwarding, not the server. `path` defaults to the project's
checkout, or to `/workspace` in a workspace with no project.

The dashboard's Agents opens the same server: one client, with every workspace of yours as an
environment, carried over your passkey's session.

You do not start or stop the server yourself. [The supervisor starts it when you ask, and stops
it once nobody uses it and no chat is at
work](<feature:The supervisor runs the agent for its owner while it is used: started and paired over the owner's own session on a socket only root opens, and stopped once nobody has used it for half an hour and no chat is at work>).
[A size can include the
agent](<feature:A size can include the agent: its workspaces serve T3 Code from boot and keep it serving while they run, an open finds it there, and a memory checkpoint resumes it serving>):
its workspaces serve it from boot and keep it serving while they run, and `spin agent` opens the
server already there.
Every flag is in [`spin agent`](/reference/cli/agent/).

## Its credential

[Nothing signs Claude Code or Codex in inside the
workspace](<feature:Nothing signs Claude Code or Codex in inside a workspace: the agent's page shows a CLI without a credential as missing, with a link to the team's model keys>).
Each reaches its provider on a key the runner's egress proxy sets on its requests: the team's
model key, or, in a workspace that is yours alone and whose team gives none, your own Claude
subscription or ChatGPT plan. The workspace holds a placeholder. [An agent without
keys](/use/agent-keys/) says how to set either.

The agent opens only once its provider accepted that credential. Until then the workspace's page
says why, with a link to the team's model keys, and `spin agent` refuses with the same reason.

Before any credential, [nothing starts or opens an agent until an administrator accepts the
third-party software terms its CLIs come
under](<feature:Nothing starts or opens an agent until an administrator accepts the third-party software terms its CLIs come under: a task's start, a workspace for the agent, `spin task new`, `spin agent` and the agent's own server in the guest are each refused with one reason and one sentence, which the New task page, the workspace page and the Inbox say before the press>):
until then `spin agent` and `spin task new` refuse, and say so. An administrator accepts them in
Admin → Extensions.

## How much it does without asking

[The installation and the team
decide](<feature:How much a workspace's agent does without asking is the installation's and its team's to decide: each new T3 Code thread starts in their runtime mode, auto-accept-edits unless they say otherwise, and none goes above their ceiling>)
the mode each new thread starts in and the ceiling none goes above. A team narrows the ceiling of
the teams above it and the installation's, never widens it.

```bash
spin team agent-policy get <team>
```

## What it reaches

The agent's user has no capability and is given only `path`. [Its traffic is marked, and it
reaches only brokered
names](<feature:An agent the supervisor starts is marked, and reaches only brokered names>).
An administrator decides which names those are: see [An agent without keys](/use/agent-keys/).

## Chats and the agent's home

```bash
spin workspace threads <workspace>
```

[The workspace lists the agent's
chats](<feature:The agent's chats listed on the workspace - titles, paths and times, never a message - reported by its supervisor>)
as its supervisor last reported them: a title, the directory, the model and a time. Never a
message. You read a chat in T3 Code.

[Each chat that ran is also a task of
yours](<feature:A person's agent tasks: each thread that ran is a task past its workspace, listed open, done today or all, with its workspace's state and since when, and marked done, snoozed until a time or taken back - the Inbox at /, grouped by what each asks of the person, with how many need them in the sidebar; `spin task` lists them with each run's state and what it asks of the person, shows one and what happened to it, and puts it away>),
kept past its workspace: the dashboard's Inbox, or `spin task`, lists them with what each asks of
you, and done and snooze put one away. [Wherever a workspace is
shown](<feature:Wherever a workspace is shown - the workspace list, its page - its agent says whether it is working, waiting for you and on what (an approval, a question, a card left open after its turn), or idle, and opens that thread in one click>),
its agent says whether it is working, waiting for you, or idle. `spin task new` gives an agent a
task, as the dashboard's New task does: T3 Code starts a chat on your text, in a workspace of the
project.

```bash
spin task list
spin task new "Fix the flaky login test" --project <project>
```

[The agent's home is a volume of its
own](<feature:The agent's home is a volume of its own: the chats and sessions outlive the workspace, kept in the installation's store as every disk is, and a new workspace mounts them at its creation>),
mounted at `/home/spin-agent-t3`. Erasing a workspace leaves its home yours, unmounted. A new
workspace mounts it when it is created and finds the chats there.

```bash
spin agent home list
spin workspace create <name> --agent-home <id>
spin agent home delete <id>
```

`delete` erases a home no workspace mounts: its chats, its key and its bytes.

## Driving other workspaces

In a workspace an API key made, `spin` needs no login of its own. [An agent there drives other
workspaces on a key it gets for the workspace's
identity](<feature:An agent in a workspace drives others with spin, on a key it gets for the workspace's own SPIFFE identity - a child of the key that made the workspace, through its host, whatever the workspace's network>).
The key is a child of the key that made the workspace. It holds no more than that key, and goes
when the workspace goes to the trash.

```bash
spin -o json workspace list
```

The call goes through the workspace's runner, whatever the workspace's network allows: an agent
in an `offline` workspace drives others too. A workspace you made yourself, in the dashboard or
with your own login, has no key to delegate from: there `spin` acts as you while a session of
yours is open ([Access](/use/access/)), or asks you to `spin login`. For keys, scopes and review,
see [Agents and automation](/use/agents/).
