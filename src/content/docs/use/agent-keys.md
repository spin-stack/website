---
title: An agent without keys
metaTitle: "Run a coding agent without its provider key on disk"
description: "Run a coding agent in a workspace with its provider key on no disk: a network rule and a team's model key or your own subscription."
reads:
  - "spin:internal/runner/egressjudge/inject.go@v20270102.01"
  - "spin:cmd/cli/cmd/team_secret.go@v20270102.01"
  - "spin:cmd/cli/cmd/team_model_key.go@v20270102.01"
  - "spin:cmd/cli/cmd/settings_subscription.go@v20270102.01"
  - "spin:configs/spin-example.yaml@v20270102.01"
---

A coding agent needs a key to talk to its provider, and a key on a workspace's disk is in every
snapshot of it and in every clone. Spinbox has what it takes for the key to never be there: the
runner's egress proxy can [stand in for a hostname and set a header from a credential the
workspace never holds](<feature:Credentials on a request: where a network rule sets one, the runner's egress proxy opens the connection and adds what the workspace never holds - a team secret, a forge token, its identity, a cloud role>).
For Claude Code and Codex, in a terminal or driven from [T3 Code](/use/agent/), that credential is [a key the team
holds](<feature:A team's own model key is the credential of Claude Code and Codex: the runner's egress proxy sets it on the agent's requests to the provider or the team's gateway, and the workspace holds a placeholder>),
or your own subscription. [Nothing signs either CLI in inside the
workspace](<feature:Nothing signs Claude Code or Codex in inside a workspace: the agent's page shows a CLI without a credential as missing, with a link to the team's model keys>).

## 1. A network rule sets the credential

An administrator [declares a policy that sets the credential](<feature:Network rules that set a credential - on which names, and which header from which credential - edited by an administrator in Admin → Network or with `spin admin policy set`, each saying the credential it sets, whether the provider took it, and who runs under it>)
in the dashboard, under Admin → Network, with `spin admin policy set`, or in the installation's config file.
Where a rule has `inject`, the runner's egress proxy stands in for the names it allows, on HTTPS, and
sets a header from the team's model key, or for Anthropic from your own subscription:

```yaml
network_policies:
  - name: models
    rules:
      - allowNames: [api.anthropic.com]
        inject:
          - {header: x-api-key, model_key: anthropic}
          - {header: authorization, prefix: "Bearer ", subscription: anthropic}
      - allowNames: [api.openai.com]
        inject: [{header: authorization, prefix: "Bearer ", model_key: openai}]
      - allowNames: [chatgpt.com]    # Codex on a person's own ChatGPT plan asks here
        inject: [{header: authorization, prefix: "Bearer ", subscription: openai}]
```

[A new installation starts with this policy](/concepts/network/#what-a-new-installation-starts-with)
under the same name, and its workspaces run under it.

A model's key, a subscription and your GitHub account go only on a request that says the workspace's
**handle** for them. Spinbox has git, `gh`, Claude Code and Codex say it, in your terminal and in a chat
alike. Any other program's request goes on as it wrote it, and so does one of those four that you logged
in yourself. A handle is no credential: it opens nothing outside the workspace.

`principal`, `broker` and `verifySNI`, which rules said before, mean nothing now: the control plane reads
them in a file with a warning of what to write.

A team cannot declare a rule that sets a header; the installation decides which names its
proxy stands in for. The header replaces whatever the workspace sent under that name, never sits
beside it.

## 2. The team sets its model key

A team's admin sets the key, read from standard input and never an argument:

```bash
spin team model-key set <team> anthropic < key.txt
spin team model-key set <team> openai --url https://llm.example.com/v1 < key.txt
```

Without `--url` the agents reach the provider's own API; with it, a gateway in front of the
provider, and the URL's hostname is the only name the key is sent to. [The key is asked of its
provider when it is
set](<feature:A team's model key is asked of its provider when it is saved and again on request: a key the provider refuses is not kept, one it could not be asked of is kept unchecked with why, and the answer is listed>):
one the provider refuses is not kept, and `spin team model-key check` asks again. A workspace of a
sub-team uses the nearest of its teams that gives a key.

A team is named by its id, its path or `me`: your personal team, which every workspace you
create without naming a team is in.

The key is sealed in the control plane's database, never answered back to a client, and given to
a runner only for a workspace of the team that runs under a rule that injects it. The guest is told
which URL and which header, never the key, and Claude Code and Codex send a placeholder there.

## Or your own subscription

In a workspace that is yours alone, where its team gives no key for the provider, your own
[Claude
subscription](<feature:A person's own Claude subscription signs Claude Code in, in the workspaces they keep alone where the team gives no Anthropic key: the runner's egress proxy sets its token on the agent's requests, and no workspace holds it>)
signs Claude Code in, and your [ChatGPT
plan](<feature:A person's own ChatGPT plan signs Codex in, in the workspaces they keep alone where the team gives no OpenAI key: the control plane holds and refreshes its tokens, one refresh at a time, the runner's egress proxy sets the access token on the agent's requests, and the workspace holds a placeholder auth.json>)
Codex. A team's key always goes first.

```bash
spin settings subscription set anthropic < token.txt
spin settings subscription set openai < ~/.codex/auth.json
```

The Claude token is the one `claude setup-token` prints; the ChatGPT plan is the `auth.json`
Codex wrote on your computer. The control plane refreshes the plan, and OpenAI then refuses the
refresh token Codex on your computer holds: Codex there is logged out at the first refresh. The
installation's policy sets the token only under a rule that names `subscription`:
the Anthropic rule above names it beside `model_key`, and the egress proxy sets whichever the
workspace has. A shared workspace, another person's, and a prebuild's build never get it. A
workspace you have shared does not get it back when you stop sharing it.
What this leaves open is in [Known gaps](/reference/security/known-gaps/).

## 3. The workspace runs under the policy

```bash
spin workspace create agent-1 --team <team> --policy models
```

A project's policies do the same for every workspace that opens it. [The agent opens only once
its provider accepted a
credential](<feature:A workspace's agent opens only on a credential its provider accepted: the workspace page's Open is off with the reason and a link to the team's model keys until one is, the API's Start and `spin agent` refuse with the same reason, and one answer decides both that and the routes the guest is given>):
until then, `spin agent` refuses with the reason.

That is the whole recipe. The CLI talks to `api.anthropic.com` by its real name, the guest's
trust store holds the installation's egress root, which its registration hands it, and the
request leaves the runner with the team's key on it. [HTTP/1.1, HTTP/2 and WebSockets all go
through](<feature:HTTP/2 to a name a rule sets a header on, the proxy's ALPN the real host's: a rule's headers set stream by stream, gRPC's trailers both ways>): [a WebSocket's handshake is a request like any other, and what follows its 101 is
carried as bytes](<feature:A WebSocket to a name a rule sets a header on: its handshake under the rule's headers and scope, then bytes each way>).

## Any other API: a team secret

A rule can set a header from a team secret instead, `inject: [{header: ..., secret: <name>}]`,
for an API that is not a model provider. A team's admin sets the secret from standard input, with
exactly the hostnames it may be sent to; a rule that injects it toward any other is refused it.

**A team secret has no handle**, and neither has an identity's token or a cloud role. A rule that sets one
sets it on every program's requests to its names, those of a site the workspace publishes among them. Who
writes such a rule gives it to all that runs in each workspace under it.

```bash
spin team secret set <team> github --hostname api.github.com < token.txt
```

With `--ref`, the team keeps the value in its own AWS Secrets Manager or Parameter Store, and the
control plane reads it as the team whenever a runner asks.

## Your own services: an identity, not a key

A key is for a provider that takes nothing else. For a service the team runs itself - a model
gateway, an internal API, a Vault - there is nothing to set and nothing to rotate: the rule names
an `identity`, the audience the token is for, and the egress proxy sets a five-minute token of the
workspace's identity in the header instead. No secret exists, in the database or anywhere.

```yaml
network_policies:
  - name: gateway
    rules:
      - allowNames: [gateway.internal.example]
        inject: [{header: authorization, identity: https://gateway.internal.example, prefix: "Bearer "}]
```

The installation names who may receive it: `identity_audiences` in the config file lists the
audiences a workspace's identity may be given for, and an installation that leaves it out gives
one for any. The service still decides which workspaces it admits.

The service verifies the token against the installation's issuer, `https://id.<domain>`, whose
discovery document and key set the installation publishes. The token's subject is
`spiffe://<domain>/t/<team>/w/<workspace>/p` - the `/p` says the egress proxy presented it on the
workspace's behalf, so the service admits what it chooses to: this workspace, every workspace of
the team, or any of the installation. It is bound to no key and says so; the egress proxy holds none of
the workspace's.

## Seeing it work, and what went wrong

```bash
spin workspace egress agent-1
spin workspace status agent-1
```

`egress` [lists each request the egress proxy read](<feature:Each request the egress proxy read, where a rule sets a credential, served or refused and why; and whether each injection's secret is the team's to give>), newest first, with the real
upstream server's status, 502 for one it could not carry through, or, for one the egress proxy refused,
why and what would let it through: a secret the team does not hold, a method or path the rule does
not allow, a GitHub account that may only read. `status` says, per injection, whether
the team holds what it is set from.

## What the egress proxy cannot do

- An upgrade to anything but a WebSocket - h2c, for one - goes nowhere: what would follow it is
  nothing a rule can read.
- A request body is read whole only where a rule must read it: to sign it as a cloud principal,
  up to 16 MiB, or to see what a GitHub request writes.
- Nothing but HTTPS on 443 is given a credential: `git` over SSH is not, and `git` over HTTPS with the
  account you connected is the way to a private repository
  ([Projects](/concepts/projects/#your-github-account)).
- A client that pins its provider's certificate does not accept the egress proxy's; it keeps its own
  key, and the rule is better left as a plain allow.
