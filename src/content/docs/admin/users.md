---
title: Users and teams
metaTitle: "Users and teams: login, roles, API keys and audit"
description: How people log in, who may register, administrators, teams and their roles, API keys, and the audit log.
reads:
  - "spin:internal/controlplane/settings/registry.go@v20270102.01"
  - "spin:cmd/cli/cmd/team.go@v20270102.01"
  - "spin:cmd/cli/cmd/apikey.go@v20270102.01"
  - "spin:internal/controlplane/server/teamserver/invitations.go@v20270102.01"
  - "spin:internal/controlplane/instancerole/instancerole.go@v20270102.01"
  - "spin:cmd/cli/cmd/team_service_account.go@v20270102.01"
  - "spin:internal/controlplane/server/middleware/admin_rpcs.go@v20270102.01"
---

## Logging in

[A user logs in to the dashboard with](<feature:Sign in with GitHub or an OIDC provider>):

- **GitHub**, or
- **any OIDC provider**: your company's identity provider, Google, Microsoft Entra ID, Okta and
  others that speak OpenID Connect.

Providers are the installation's alone. A security admin configures them in **Admin → Security**.
Spinbox has no multi-factor authentication of its own for a login: require it in your provider. An
administrator's login administers only once they confirm it with a passkey, once per login
([Administrators](#administrators)).

The first administrator logs in with a one-time password, which the control plane makes at its first
start and prints on its own machine, and replaces it at that login
([Set up on AWS](/aws/setup/)). Once a provider works, password login can be turned off.

The CLI logs in through the dashboard, [with a code the user approves](<feature:Device login for a terminal>) (see [The CLI](/use/cli/)).
Sessions last seven days by default.

## Who may register

| Mode | Who can create an account |
|---|---|
| `closed` | Nobody |
| `allowlist` | The addresses and domains listed, and an address a team invites. The default, with nobody on the list. |
| `open` | Anyone who can log in with a provider |

## Administrators

An **instance administrator** holds one or more of the installation's roles, and sees the Admin
section of the dashboard and the `spin admin` commands as those roles allow:

| Role | Can |
|---|---|
| Operator | Run the fleet: runners and their classes, sizes, releases, storage, jobs, and other people's workspaces |
| Security admin | Decide who gets in and what they reach: identity providers, registration, network policies, people's keys and passkeys, audit settings, and these roles. Hold a workspace, release one held [for what its kernel refused](/security/kernel-protection/), and say which [kernel policies](/admin/operations/#kernel-policies) there are |
| Auditor | Read what the other two read, and change nothing |

A login administers nothing until its administrator confirms it with a passkey. `spin login` asks
whether that computer is to administer too, on the page that approves it. An API key never does. Nobody
is given a role before they have a passkey. The one exception is a login with the first administrator's
one-time password, or with the link below.

The first administrator holds all three roles. A security admin grants and revokes roles in
**Admin → Roles**, and disables a user in **Admin → Users**.

```bash
spin admin roles list
spin admin roles grant ana@example.com operator security_admin
```

An administrator who lost every passkey makes a link on the control plane's machine, in a shell through
Session Manager. It logs them in once, within ten minutes, to add a new passkey:

```bash
sudo spin-controlplane bootstrap-password --for you@example.com --clear-passkeys
```

## Teams

A team holds what its members' workspaces share: secrets, model keys, network policies.
A workspace created with `--team` is in the team for as long as its owner is a member. A
[project](/concepts/projects/) belongs to a team, and a workspace opened from it is in the
project's team, whoever opens it. Being in a team lets nobody else in: only a workspace's owner
logs in to it, and the guests the owner adds.

| Role | Can |
|---|---|
| [Owner](<feature:Teams, with owner, admin and member>) | Everything, including deleting the team. One per team, who can hand it to another member. |
| Admin | Manage members and the team's settings |
| Member | Have workspaces in the team |

```bash
spin team create platform --description "Platform team"
spin team create api --parent /platform
spin team member add /platform ana@example.com --role member
spin team member list /platform
spin team member transfer /platform <user-id>   # the new owner; you stay as an admin
```

Teams can be nested under a parent team, and a team is named by its path, as
`/platform/api`. A person is added by the address they log in with, or by their user id.
[An address with no account yet is invited](<feature:A team invites an address with no account: it is a member at its first login within 7 days, admitted past the allowlist>):
the invitation is mailed where the installation can send mail, and otherwise the command prints a
link to send them. Logging in with that address within 7 days makes them a member, even where the
allowlist does not list it.

A member removed from a team loses its workspaces at once, terminals and port connections
included: [membership is checked at the time of every action](/security/identity/).

## API keys

Users create API keys for scripts and agents ([Automation and API keys](/use/agents/)); what a key
can and cannot do is [Identity and access](/security/identity/#api-keys). Every instance administrator
sees every user's keys in **Admin → Users**, and a security admin revokes them.

A team's admins and owner make the team's service accounts. A service account is the team's, not a
person's: its keys keep working when whoever made them is disabled or leaves the team. A key reads
the team, its projects and their prebuilds, and nothing else.

```bash
spin team service-account create /platform deploy
spin team service-account key create /platform deploy ci --scope project:read
```

## The audit log

**Admin → Audit log** [lists who did what](<feature:An audit log>): logins and failed logins, sessions revoked, workspaces
created, started, stopped, recovered and deleted, changes to teams, to settings and to users, and
runners registered. Nothing in the API can change or delete an entry. The installation deletes an
entry once it is older than the **Audit log (days)** setting says.
