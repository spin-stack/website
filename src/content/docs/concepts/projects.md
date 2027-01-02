---
title: Projects and repositories
metaTitle: "Projects: open a repository's workspace from a URL"
description: How a project ties a repository to the shape of its workspace, and how you open one from a URL, prebuild its refs and connect your GitHub account.
reads:
  - "spin:cmd/cli/cmd/project.go@v20270102.01"
  - "spin:cmd/cli/cmd/project_prebuild.go@v20270102.01"
  - "spin:cmd/cli/cmd/open.go@v20270102.01"
  - "spin:cmd/cli/cmd/git.go@v20270102.01"
---

A project is [a repository and the shape of the workspace that opens it](<feature:A team's projects: a repository and the shape of the workspace that opens it>).
The shape is the image, the size and the network policies. The project also names the ref a
workspace opens at.

The guest of a workspace made from a project clones the repository into
`/workspace/<repository name>` and runs the repository's own `.spin.yaml` tasks there: `create`
once, and `start` at every start. The tasks run as the workspace's user, `spin`, not as root: put `sudo`
before what needs root. One that fails for want of it says so. A workspace whose clone would be refused is refused when you
create it, and the refusal says what to change: a GitHub account that does not reach a private
repository, or network policies that do not reach the forge.

## A project's team

A project belongs to a team: the one `--team` names, or your personal team. The members of that
team, and of every team below it, see the project and open workspaces of it. Its members make
projects in it, and its admins and owners change and delete them. The installation's
administrators may do all of it. An installation can keep making projects to its administrators,
with `project_creation` in the [configuration file](/reference/configuration/file/).

```bash
spin project create --repository <https-url>
spin project create --team <team> --name <name> --repository <https-url> --ref <branch> --size <size>
spin project list
```

`--repository` alone is enough: the project takes the repository's name and opens at its default
branch.

`spin project list` lists the projects you see by team, your personal team's first as `me`. A
command names a project by its slug, or by its team and slug where two of your teams have one of
that slug: `me/<slug>`, `/<team>/<slug>`.

A workspace opened from a project is in the project's team, whoever opens it, with that team's
secrets and model keys. Nobody else is in your personal team, so a project meant for others goes in
a team they are in. An administrator can make everybody in the installation a member of a team,
with `spin team everybody`. A key of a team's service account reads the team's projects and their
prebuilds, and changes none.

A project's admins move it to another team they are in, with every workspace of it:

```bash
spin project move <project> --team <team>
```

The move is refused, naming them, where a workspace's owner is not in the new team or a team below
it. The project's prebuilds are given up, and its refs are built again in the new team. See
[spin project](/reference/cli/project/).

## Opening from a URL

You can [open a repository, a branch, a commit or a pull request from its URL](<feature:Open a repository, branch, commit or pull request from its URL, in the dashboard (/launch) and from the terminal>):
on the dashboard's `/launch` page, or from the terminal with [spin open](/reference/cli/open/).

```bash
spin open https://github.com/<owner>/<repository>
spin open https://github.com/<owner>/<repository>/tree/<branch>
spin open https://github.com/<owner>/<repository>/commit/<sha>
spin open https://github.com/<owner>/<repository>/pull/<n>
```

The project is found by its repository among the projects you see. When more than one has it,
`--project` says which, by slug or by team and slug. When no project has the repository,
`spin open` asks to make a personal one, with every default, and opens that.

A plain repository URL opens at the project's ref. A workspace can also be
[opened at a commit or at a pull request, which is checked out as `pr-<n>`](<feature:A workspace opened at a commit or a pull request, checked out as pr-%3Cn%3E>).

The workspace is made in the project's team, and sized by the project's size unless `--size`
names another. `spin open` ends in `spin ssh`, which logs in with a key you
added (`spin ssh-key add`), unless you pass `--no-connect`.

To open a project by its slug instead of a URL:

```bash
spin workspace create --project <slug> --ref <branch-or-tag>
```

## Prebuilds

A project can name refs to prebuild. Each one is built as it moves, and the result is a
snapshot. [A workspace that opens the project at that ref is cloned from its prebuild](<feature:Prebuilds of a project's refs, as the floor of the workspaces that open them>),
so it starts from what the build already made. Its first boot then brings the checkout to the
commit, pull request or ref you opened.

### What a build runs

A build clones the repository and runs the `create` task of its `.spin.yaml`. `start` and `stop`
run in the workspaces opened from a prebuild, and in no build. Put what a workspace should find
done at its first start, such as pulled images, in `create`.

[What `create` installs with mise, Go or pnpm is in one place outside any home](<feature:What a workspace's tasks install - tools with mise, Go's modules, pnpm's packages - is in one place outside any home, which a task, a person's session and an agent are pointed at alike and root alone writes>),
and your sessions, the tasks and the agents all use it from there.

Write `create` so that it can run twice, because a build made on an earlier build's disk runs it
again there:

```yaml title=".spin.yaml"
tasks:
  create:
    cmds:
      - docker network inspect dev || docker network create dev
```

A `create` that fails on an earlier build's disk is built again from the image. It may run for 30
minutes, or for as long as a `timeout` on the task says, up to 50. A `create` stopped at its limit
has failed, and the build's page shows what it wrote.

The disk is then scanned for credentials, and a prebuild with a finding is never ready.

### What a build can read

A build is made as the project, not as a person. It reads a private repository on GitHub with a
token for that repository alone, which reads its contents and nothing else. The installation's read
app gives that token (`spin admin forge create --read-app`). Without a read app installed on the
repository's owner, a build reads public repositories only. Whoever names a project's repository and prebuild refs must be able to
read it themselves.

### Naming the refs, and building one now

```bash
spin project create --repository <https-url> --prebuild-ref <branch>
spin project prebuilds <project>
spin project prebuild <project> <ref>
```

`spin project prebuilds` lists each build of a ref at a commit and what became of it, and each ref
whose next build waits, with what for.
`spin project prebuild` builds a ref now, at the commit the forge says it is at. A commit whose
build failed is built again. Only those who may change the project can run it.

An installation can retire a ready prebuild that no workspace has opened for a while, and a new
installation does so after 30 days. The project's next open then starts from the image. See
[Snapshots](/concepts/snapshots/).

## Your GitHub account

A private repository on GitHub is cloned with the workspace owner's own account. You
[connect your GitHub account once](<feature:Your GitHub account, connected once: private repositories cloned and pushed with nothing on the disk>),
and it clones and pushes your workspaces' private repositories. The control plane keeps the
token. The runner's egress proxy sets it on what git and `gh` ask of GitHub, where a network policy such
as `agent-github` says so, so no workspace's disk holds it. Your token goes only to the repositories of
the workspace's project for a push.

Connect in the dashboard, under Settings → Git, or
[from the CLI, with a code you enter on GitHub's page](<feature:Your GitHub account connected from the CLI, with a code entered on GitHub's page>):

```bash
spin git connect
spin git list
```

Either way, GitHub asks you to authorize the installation's app. The token never reaches your
machine. `spin git connect` needs "Enable Device Flow" checked on the installation's GitHub App.

To choose a repository for a project,
[list the repositories your account reaches](<feature:A repository picked from the ones your account reaches>),
or only those whose name has a query in it:

```bash
spin git repos
spin git repos <query>
```

`spin git disconnect github` forgets the account and has GitHub revoke the token. See
[spin git](/reference/cli/git/).
