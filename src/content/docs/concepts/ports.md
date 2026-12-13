---
title: Ports and sharing
metaTitle: "Ports and sharing: reach a workspace's services"
description: How to reach a service running in a workspace over HTTPS, who can reach it, and how to share it with other people or make it public.
reads:
  - "spin:cmd/cli/cmd/port.go@v20261213.02"
  - "spin:cmd/cli/cmd/portaccess.go@v20261213.02"
---

A service listening on a TCP port in a workspace [can be reached through the installation's
proxy, at its own HTTPS address](<feature:Published ports at https://{port}-{workspace}.{domain}: private, shared or public>):

```
https://<port>-<workspace>.ws.<domain>
```

The proxy holds the certificate. Nothing on the network connects to the workspace directly:
the runner carries each connection over the machine's vsock to the relay.

## Publishing a port

```bash
spin port listening api
spin port publish api 3000
spin port publish api 3000 --description "dev server"
spin port list api
spin port unpublish api 3000
```

`spin port listening` lists the TCP ports something in a running workspace listens on, as its
guest last said: what `spin port publish` can open at an address.

A published port is **private** unless `--access` says otherwise: only you can reach it,
after logging in to the dashboard in the same browser.

If the service itself speaks TLS, publish it with `--https`. The proxy then speaks TLS to it,
without checking its certificate, and the port is reached as `<port>s-<workspace>` instead.

Port 22 is always reachable by the workspace's owner, for SSH. It needs no publishing, and is not
listed.

## Who can reach it

| Access | Who |
|---|---|
| `private` | You. The default. |
| `shared` | You, and the people you share it with. |
| `public` | Anyone, with no login. |

```bash
spin port share api 3000 ana@example.com
spin port access api 3000 shared
spin port access api 3000 public
spin port access api 3000 private
spin port unshare api 3000 ana@example.com
```

A person is named by the email they log in with or by their user id. Sharing a port with
someone does nothing until its access is `shared`, so it never quietly opens a port that was
private. Going back to `private` keeps whom it is shared with for next time. Unsharing takes
effect on the person's next request.

A `public` port goes back to `private` when the workspace stops, fails or is quarantined. Whether ports may be
made public at all is the administrator's decision; it is off by default.

For a workspace that belongs to a team, everyone let in must still be a member of the team.
Removing someone from the team closes the connections they already have.

## From your own machine

To reach a port on `localhost` instead, forward it over SSH:

```bash
spin ssh api -- -L 3000:localhost:3000
```
