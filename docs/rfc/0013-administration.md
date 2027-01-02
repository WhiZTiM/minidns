# 0013: Administration, users and permissions

- Status: Draft
- Author: TBD
- Date: 2026-12-26

## Summary

minidns supports several users with four fixed roles: root, admin, editor and viewer. Each role
includes everything the one below it can do. Users, tokens and session keys are replicated, so a login
works on every node. There are no custom roles and no per-object permissions.

## Motivation

A household often has one person who runs the network and others who should be able to see why a site
is blocked, or allow it, without being able to remove a node or change upstreams. A full permission
system would be more to build, test and explain than this need justifies.

## Proposal

### Roles

| Role | Intended for | Can |
| --- | --- | --- |
| `viewer` | Someone who wants to look | Read DNS data, statistics, health and cluster state |
| `editor` | Someone who manages names | Everything a viewer can, and change zones, records, client groups, blocklists and allowed or blocked names |
| `admin` | Someone who runs the service | Everything an editor can, and change upstreams, routing rules, settings and node overrides, manage users up to admin, read the audit log, export and import |
| `root` | The owner | Everything an admin can, and manage cluster membership and weights, apply or discard changes that were set aside, manage other root and admin users |

```mermaid
flowchart LR
    subgraph root["root: cluster membership, set-aside changes, admins"]
        subgraph admin["admin: upstreams, rules, settings, users, audit, export"]
            subgraph editor["editor: zones, records, client groups, blocklists, names"]
                viewer["viewer: read DNS data,<br/>statistics, health"]
            end
        end
    end
```

| Action | viewer | editor | admin | root |
| --- | --- | --- | --- | --- |
| Read DNS data and health | yes | yes | yes | yes |
| Read the query log | setting | yes | yes | yes |
| Change zones, records, lists and names | | yes | yes | yes |
| Change upstreams, rules and settings | | | yes | yes |
| Create and remove viewers and editors | | | yes | yes |
| Create and remove admins | | | | yes |
| Add or remove nodes, change weights | | | | yes |
| Apply or discard changes that were set aside | | | | yes |

- Whether viewers can read the query log is a setting, off by default, because the log shows what
  everyone in the house looks at.
- Each dynamic setting declares the role needed to change it. Most need admin. A few that can cut off
  access need root.
- No role can read a secret back. Passwords, tokens and the cluster key are write-only.

### The root user

- The first user, created during setup, is root. Setup needs the one-time code that a fresh node
  prints to its log, as described in [0008](0008-api-design.md), so that the first person to reach
  the port cannot claim the node.
- There is always at least one root user. The last one cannot be removed or demoted.
- If the root password is lost, a command run on a node resets it. Whoever has a shell as the service
  user on a node already controls that node. The command talks to the running process over a local
  socket that only the service user can open. If the process is not running, it writes to the
  database directly.
- The reset works on any node and in any cluster state, including while writes are halted and while
  there is no primary. That is when it is most likely to be needed. It takes effect on that node at
  once, because logging in is served locally.
- If the node can reach a primary, the reset is sent there as an ordinary write of the kind `reset`,
  and reaches every node through the journal. If it cannot, or if the command is run with
  `--this-node-only`, the node writes the entry to its own journal. That forks its history on
  purpose, and it is brought back as [0006](0006-clustering-data.md) describes. The option is for
  someone who wants to get into one node that they have cut off from the others.
- It is the one write that a node which is not primary may make. It changes one user and nothing
  else. The node appends it to its own journal as a changeset of the kind `reset`. If the node
  follows a primary, or finds one later, its history has forked from the primary's by that one
  entry. That is handled like any fork in [0006](0006-clustering-data.md): the node offers the
  changeset to the primary and takes the primary's history.
- The primary always applies a `reset`, whatever happened to the user meanwhile. Otherwise a reset
  made during a split could lose to an older password and stop working once the cluster is whole.
  Between two resets of one user, the one that the primary handles last is in use.

### Authentication

- **Passwords** are stored as salted hashes made with Argon2id
  ([ADR 0005](../adr/0005-argon2id-for-passwords.md)). The cost is chosen so that a login takes a
  fraction of a second on the reference machine, and is stored with each hash so that it can be
  raised.
- **Sessions** for browsers are signed cookies. The signing keys are replicated, so any node can
  check a session, and they are rotated periodically. A browser sends a cookie only to the host that
  set it, so a user who opens the UI at another node's address logs in again there. Logging in works
  on any node, with or without a primary.
- **Your own password.** Every user can change their own password, whatever their role.
- **API tokens** are for scripts. A token belongs to a user and has a role, an optional expiry and a
  name. On every request it acts with its own role or its user's current role, whichever is lower.
  Only its hash is stored.
- **Login attempts** are rate limited per address and per user, on each node.
- The node that serves a request checks the session or token itself, including when the request was
  routed from another node.

### Replication

Users and tokens are items, and follow [0006](0006-clustering-data.md). If one side of a split
removed a user or revoked a token, it stays removed once the split heals, whichever side's primary
stays: such a removal always applies. A shell reset always applies too. Any other change to a user
that was made on the side that gave way, such as a new role or password, is made again if the user
was not changed on the primary's side meanwhile. Otherwise it is set aside for root to apply or
discard.

Healing a split cannot leave the cluster without a root user. The primary validates every change it
makes again, and one that would remove or demote the last root is set aside as invalid.

### Audit log

Every write records who made it, from which address, through which node, and which changeset it
produced. Actions that minidns takes by itself, such as recording a refreshed list, are recorded with the system as the author. The
audit log is kept with the changeset journal, which is replicated, and is readable by admin and root.

### Export and import

An export made by an admin leaves out password hashes, token hashes, session signing keys and cluster
members. Only root can export or import those. Otherwise an admin could become root by importing a
user, or forge a session from an exported key.

### Transport

The API can be served over HTTPS with a certificate supplied by the administrator, or one the node
generates for itself. Plain HTTP remains available for the first setup and for networks where a
self-signed certificate causes more trouble than it prevents. The UI warns when a password is about to
be sent over plain HTTP.

## Alternatives

- **One shared password,** as in Pi-hole. Simplest, but there is then no way to give someone limited
  access, and no record of who changed what.
- **Custom roles and per-zone permissions.** Useful in organisations. At home they are more surface to
  get wrong.
- **External identity providers** through OIDC. Popular in homelabs, and a good later addition, but it
  must never be the only way in: the identity provider probably depends on this DNS server.
- **Root as a flag on admin** instead of a role. Equivalent, and one fewer name, but "root" makes clear
  in the UI who can change the cluster.

## Open questions

1. Is 8 MiB and one pass the right default cost for Argon2id? It is to be measured on a Pi Zero W,
   where a login should take under a second.
2. Should editors be limited to some zones or some client groups? The proposal says no.
3. Should two-factor authentication be offered for root?
4. Should HTTPS with a self-generated certificate be on by default?
5. How long is the audit log kept, and is it replicated in full or only held by the node that was
   primary?
