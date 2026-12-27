---
title: An agent without keys
metaTitle: "Run a coding agent without its provider key on disk"
description: "Run a coding agent in a workspace with its provider key on no disk: a brokered rule and a team's model key or your own subscription."
reads:
  - "spin:internal/runner/egressproxy/inject.go@v20261227.01"
  - "spin:cmd/cli/cmd/team_secret.go@v20261227.01"
  - "spin:cmd/cli/cmd/team_model_key.go@v20261227.01"
  - "spin:cmd/cli/cmd/settings_subscription.go@v20261227.01"
  - "spin:configs/spin-example.yaml@v20261227.01"
---

A coding agent needs a key to talk to its provider, and a key on a workspace's disk is in every
snapshot of it and in every clone. Spinbox has what it takes for the key to never be there: the
runner's egress proxy can [stand in for a hostname and set a header from a credential the
workspace never holds](<feature:Brokered names: the runner's egress proxy stands in and adds what the workspace never holds - a team secret, a forge token, its identity, a cloud role>).
For the agent the workspace's supervisor runs - Claude Code and Codex, driven from
[T3 Code](/use/agent/) - that credential is [a key the team
holds](<feature:A team's own model key is the credential of Claude Code and Codex: the runner's egress proxy sets it on the agent's requests to the provider or the team's gateway, and the workspace holds a placeholder>),
or your own subscription. [Nothing signs either CLI in inside the
workspace](<feature:Nothing signs Claude Code or Codex in inside a workspace: the agent's page shows a CLI without a credential as missing, with a link to the team's model keys>).

## 1. The installation brokers the provider for the agent

An administrator declares a policy in the installation's config file (or in the dashboard under
Admin → Network). A brokered rule has the runner's egress proxy stand in for the names it allows,
on HTTPS, and set a header from the team's model key, or for Anthropic from your own subscription:

```yaml
network_policies:
  - name: models
    rules:
      - allowNames: [api.anthropic.com]
        broker: true
        principal: agent
        inject:
          - {header: x-api-key, model_key: anthropic}
          - {header: authorization, prefix: "Bearer ", subscription: anthropic}
      - allowNames: [api.openai.com]
        broker: true
        principal: agent
        inject: [{header: authorization, prefix: "Bearer ", model_key: openai}]
      - allowNames: [chatgpt.com]    # Codex on a person's own ChatGPT plan asks here
        broker: true
        principal: agent
        inject: [{header: authorization, prefix: "Bearer ", subscription: openai}]
```

[A new installation starts with this policy](/concepts/network/#what-a-new-installation-starts-with)
under the same name, and its workspaces run under it.

`principal: agent` has the rule stand in for the agent's requests alone, not for what you run in
your own shell. A team cannot declare a brokered rule; the installation decides which names its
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
installation's policy sets the token only under a rule for the agent that names `subscription`:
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
through](<feature:HTTP/2 to a brokered name, the proxy's ALPN the real host's: a rule's headers set stream by stream, gRPC's trailers both ways>): [a WebSocket's handshake is a request like any other, and what follows its 101 is
carried as bytes](<feature:A WebSocket to a brokered name: its handshake under the rule's headers and scope, then bytes each way>).

## Any other API: a team secret

A rule can set a header from a team secret instead, `inject: [{header: ..., secret: <name>}]`,
for an API that is not a model provider. A team's admin sets the secret from standard input, with
exactly the hostnames it may be sent to; a rule that injects it toward any other is refused it.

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
        broker: true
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

`egress` [lists each request the egress proxy read to a brokered name](<feature:Each request to a brokered name as the proxy read it, served or refused and why; and whether each injection's secret is the team's to give>), newest first, with the real
upstream server's status, 502 for one it could not carry through, or, for one the egress proxy refused,
why and what would let it through: a secret the team does not hold, a method or path the rule does
not allow, a GitHub account that may only read. `status` says, per injection, whether
the team holds what it is set from.

## What the egress proxy cannot do

- An upgrade to anything but a WebSocket - h2c, for one - is refused with 501: what would follow
  it is nothing a rule can read.
- A request body is read whole only where a rule must read it: to sign it as a cloud principal,
  up to 16 MiB, or to see what an agent's GitHub request writes.
- Nothing but HTTPS on 443 is brokered: `git` over SSH is not, and `git` over HTTPS with the
  account you connected is the way to a private repository
  ([Projects](/concepts/projects/#your-github-account)).
- A client that pins its provider's certificate does not accept the egress proxy's; it keeps its own
  key, and the rule is better left as a plain allow.
