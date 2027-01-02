---
title: An agent UI in a workspace
metaTitle: "An agent UI in a workspace with T3 Code"
description: Open T3 Code in a workspace, see what credential its agent uses and what it reaches, where its chats live and how it drives other workspaces.
reads:
  - "spin:cmd/cli/cmd/agent.go@v20270102.01"
  - "spin:cmd/cli/cmd/agent_site.go@v20270102.01"
  - "spin:cmd/cli/cmd/workspace_github.go@v20270102.01"
  - "spin:cmd/cli/cmd/workspace_threads.go@v20270102.01"
  - "spin:cmd/cli/cmd/workload.go@v20270102.01"
  - "spin:cmd/cli/cmd/task.go@v20270102.01"
  - "spin:cmd/cli/cmd/team_agent_policy.go@v20270102.01"
---

A workspace can run an agent UI of its own. [T3 Code runs in the
workspace](<feature:An agent UI: T3 Code in a workspace as its agent user, over the owner's SSH session - from `spin agent` on the person's computer, or in the dashboard's Agents, one client with every workspace of the person's as an environment, carried over a passkey's session>),
as you, and drives Claude Code and Codex from a browser: threads, checkpoints, and switching between
them. It is built and tested, and it is also the part of Spinbox with the least day-to-day use so far.

## Open it

```bash
spin agent <workspace>
spin agent <workspace> <path> --start
```

The server listens on the workspace's loopback alone. Your own SSH session forwards it to your
computer, and the command prints a link that pairs your browser with it. `--port` picks the
local port. Ctrl-C ends the forwarding, not the server. `path` defaults to the project's
checkout, or to `/workspace` in a workspace with no project.

The dashboard opens the same server. T3 Code is its first page, as **Agents**: one client, with every
workspace of yours as an environment, carried over your passkey's session.

You do not start or stop the server yourself. [A workspace started with the installation's agents
extension serves it from boot](<feature:A workspace started with the agents extension serves T3 Code from boot and keeps it serving while it runs, whatever its size: an open finds it there, and a memory checkpoint resumes it serving>),
whatever its size, and keeps it serving while it runs. A workspace whose agent could not open yet as it
started, for want of a credential say, starts it when you ask, and [its supervisor stops it after half an hour with nobody using it and no
chat at
work](<feature:The supervisor runs the agent for its owner while it is used: started and paired over the owner's own session on a socket only root opens, and stopped once nobody has used it for half an hour and no chat is at work>).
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
under](<feature:Nothing starts or opens an agent until an administrator accepts the third-party software terms its CLIs come under: a task's start, a workspace for the agent, `spin task new`, `spin agent` and the agent's own server in the guest are each refused with one reason and one sentence, which a project's page, the workspace page and Workspaces' first steps say before the press>):
until then `spin agent` and `spin task new` refuse, and say so. An administrator accepts them in
Admin → Extensions.

## How much it does without asking

[The installation and the team
decide](<feature:How much a workspace's agent does without asking is the installation's and its team's to decide: each new T3 Code thread starts in their runtime mode, auto-accept-edits unless they say otherwise, and none goes above their ceiling>)
the mode each new thread starts in and the ceiling none goes above. A team narrows the ceiling of
the teams above it and the installation's, never widens it. The modes, from the narrowest, are
`approval-required`, `auto-accept-edits`, `auto` and `full-access`. A new installation's agents
start in `auto`, and one that people already use keeps `auto-accept-edits` until an administrator
says otherwise.

```bash
spin team agent-policy get <team>
spin team agent-policy set <team> --default auto-accept-edits --max auto
```

The mode is a default more than a limit: the agent has `sudo`, and could change the file that holds it.

## One user

You, your agent and the desktop are one user of the workspace, `spin`, with `sudo` and no password. So the
agent reads and changes what you have in there: your shell's settings and history, your dotfiles, what you
log in to, and the desktop's browser with its sessions. The boundary is the workspace: what you do not
want your agent to have, keep out of it.

What holds the agent is what holds root in any workspace: the runner decides what leaves the machine, and a
credential the egress proxy sets never enters it.

## What it reaches

The agent reaches every site the workspace's [network policies](/concepts/network/) open, as you do from a
terminal. A misled agent can send the project's code to any of them, so open few. What is recorded says
the workspace, not whether you or the agent did it.

[Your GitHub account, a model's key and a subscription go only on what git, `gh`, Claude Code and Codex
ask](<feature:What git, gh, Claude Code and Codex ask of the forge and the models says the workspace's handle, by which alone the host sets its owner's credentials>).
Any other program's request goes on as it wrote it. See [An agent without keys](/use/agent-keys/).

### Sites

A site is one exact hostname. Allowing one opens it for everything in the workspace, past its own
policies, and adds no secret to the requests. It has to be one that some policy the workspace could run
under opens ([One site at a time](/concepts/network/#one-site-at-a-time)):

```bash
spin workspace site allow <workspace> registry.npmjs.org
spin workspace site list <workspace>
spin workspace site remove <workspace> registry.npmjs.org
```

`spin project site`, `spin team site` and `spin admin site` allow one for the workspaces under them that
take their policies from there, and those running take it at once. `block` closes a site, whatever is
allowed below. What was refused is on the workspace's **Traffic** tab and in
`spin workspace egress`, each row with what would let it through.

### Your GitHub account

Under a policy such as `agent-github`, git, `gh` and the agents use the GitHub account
[you connected](/concepts/projects/#your-github-account), through the egress proxy. You choose how
much of it, when you create the workspace or start a task (`--github`), or while it runs:

```bash
spin workspace github <workspace> full   # reads what you can; writes to the project's repositories
spin workspace github <workspace> read   # reads what you can; a push or a pull request is refused
spin workspace github <workspace> none   # reads public repositories only, as nobody
```

`full` is what a workspace of a project has when nobody says. One of no project has `none` until you say
otherwise, and at `full` its git and `gh` read and write every repository you reach where the
installation's GitHub App is installed. You and the agent are one user there, so it holds for you too. No
review is approved or dismissed from a workspace: you do that on GitHub.

A running workspace follows a change within a
minute. Letting somebody into the workspace takes your GitHub account and your own Claude or
ChatGPT subscription from its agent, and taking them out again does not give either back.

## Chats and the agent's home

```bash
spin workspace threads <workspace>
```

[The workspace lists the agent's
chats](<feature:The agent's chats listed on the workspace - titles, paths and times, never a message - reported by its supervisor>)
as its supervisor last reported them: a title, the directory, the model and a time. Never a
message. You read a chat in T3 Code.

[Each chat that ran is also a task of
yours](<feature:A person's agent tasks: each thread that ran is a task past its workspace, listed open, done today or all, with its workspace's state and since when, and marked done or taken back - on Workspaces, where / opens: what asks for the person is a card in Needs you, what a run left is a row in To review, and how many workspaces need them is in the sidebar; `spin task` lists them with each run's state and what it asks of the person, shows one and what happened to it, and puts it away>),
kept past its workspace. The dashboard's **Workspaces** lists them, where what asks for you is a card
under **Needs you** and what a run left is a row under **To review**. `spin task` lists the same
tasks, and `done` takes one off the list. [A finished task is still found once its workspace is
erased](<feature:A finished task is found once its workspace is erased: its project's page lists the person's own closed tasks under Past work, and search finds any of their tasks by a word of its title>),
under **Past work** on its project's page and in search.

[Wherever a workspace is
shown](<feature:Wherever a workspace is shown - the workspace list, its page - its agent says whether it is working, waiting for you and on what (an approval, a question, a card left open after its turn), or idle, and opens that thread in one click>),
its agent says whether it is working, waiting for you, or idle.

`spin task new` gives an agent a task, as **Start** on the project's page does: T3 Code starts a
chat on your text. It runs in your running workspace of the project, else in your newest stopped
one, else in a new one. [In a workspace that has a chat, or had one, the task gets a checkout and a
branch of its own](<feature:A task sent to a project that comes to a workspace where a chat works, or worked, has a checkout and a branch there of its own, and so a pull request of its own: from what the workspace's ref is by then, with the project's create step run in it before the agent starts, unless the task was sent from inside a workspace, and what went wrong with either said on the task; one sent to a workspace by its name goes on with the work in its checkout>), and so a pull request of
its own. `--fresh` always makes a new workspace. `--workspace` names one of yours, and goes on with the
work in its checkout:

```bash
spin task list
spin task new "Fix the flaky login test" --project <project>
spin task new "Now add a test for it" --workspace <workspace>
spin task done <task>
```

[The agent's home is a directory on its workspace's
disk](<feature:The agent's home is its person's, a directory of their workspace's disk: its chats and sessions are kept across a stop and a start as the disk is, and erased with it>),
`/home/spin`, which is yours too. Its chats and sessions are kept across a stop and a start, as the disk is,
and are erased with the workspace.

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
yours is open ([Access](/use/access/)), and reaches the workspace's own project alone. In one of no
project it asks you to `spin login`. A workspace that somebody else was let into
carries no key either. For keys, scopes and review,
see [Agents and automation](/use/agents/).
