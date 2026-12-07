---
title: Users and teams
metaTitle: "Users and teams: sign-in, roles, API keys and audit"
description: How people sign in, who may register, administrators, teams and their roles, API keys, and the audit log.
reads:
  - "spin:internal/controlplane/settings/registry.go@v20261206.02"
  - "spin:cmd/cli/cmd/team.go@v20261206.02"
  - "spin:cmd/cli/cmd/apikey.go@v20261206.02"
  - "spin:internal/controlplane/server/teamserver/invitations.go@v20261206.02"
---

## Signing in

[A user signs in to the dashboard with](<feature:Sign in with GitHub or an OIDC provider>):

- **GitHub**, or
- **any OIDC provider**: your company's identity provider, Google, Microsoft Entra ID, Okta and
  others that speak OpenID Connect.

Providers are configured in **Admin → Security**. [A provider can be the installation's, or a
team's own](<feature:A team's own identity providers>). Spinbox has no multi-factor authentication of its own: require it in your provider.

The first administrator signs in with a password, from the one-time password the install wrote.
Once a provider works, password sign-in can be turned off.

The CLI signs in through the dashboard, [with a code the user approves](<feature:Device login for a terminal>) (see [The CLI](/use/cli/)).
Sessions last seven days by default.

## Who may register

| Mode | Who can create an account |
|---|---|
| `closed` | Nobody |
| `whitelist` | The addresses and domains listed, and an address a team invites. The default, with nobody on the list. |
| `open` | Anyone who can sign in with a provider |

## Administrators

An **instance administrator** sees the Admin section of the dashboard and the `spin admin`
commands. An administrator makes another user one, or disables a user, in **Admin → Users**.

## Teams

A team holds what its members' workspaces share: secrets, network policies, identity providers.
A workspace created with `--team` is in the team for as long as its owner is a member. Being in
a team lets nobody else in: only a workspace's owner logs in to it, and the guests the owner
adds.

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
`/platform/api`. A person is added by the address they sign in with, or by their user id.
[An address with no account yet is invited](<feature:A team invites an address with no account: it is a member at its first login within 7 days, admitted past the allowlist>):
the invitation is mailed where the installation can send mail, and otherwise the command prints a
link to send them. Signing in with that address within 7 days makes them a member, even where the
whitelist does not list it.

A member removed from a team loses its workspaces at once, terminals and port connections
included: [membership is checked at the time of every action](/security/identity/).

## API keys

Users create API keys for scripts and agents ([Automation and API keys](/use/agents/)); what a key
can and cannot do is [Identity and access](/security/identity/#api-keys). Administrators see and
revoke every user's keys in **Admin → Users**.

## The audit log

**Admin → Audit** [lists who did what](<feature:An audit log>): sign-ins and failed sign-ins, sessions revoked, workspaces
created, started, stopped, recovered and deleted, changes to teams, to settings and to users, and
runners registered. Nothing in the API can change or delete an entry.
