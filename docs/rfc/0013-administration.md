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
| `root` | The owner | Everything an admin can, and manage cluster membership and weights, resolve conflicts, leave safe mode, manage other root and admin users |

```mermaid
flowchart LR
    subgraph root["root: cluster membership, conflicts, safe mode, admins"]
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
| Resolve conflicts, leave safe mode | | | | yes |
| Write while in safe mode | | | | yes |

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
- It is the one write that a node which is not primary may make. It changes one user and nothing
  else. It is stamped with a tenure of its own: the highest term the node has seen, with this node,
  and the tenure the node last followed as its parent. The node's next real claim takes a higher
  term, so the two never collide.
- The new password is marked as a reset. When users are merged in
  [0006](0006-clustering-data.md), a reset password beats any other, and between two resets the
  one from the higher tenure wins. Otherwise a reset made during a split could lose to an older
  password and stop working once the cluster is whole.

### Authentication

- **Passwords** are stored as salted hashes made with a deliberately slow function. The cost is chosen
  so that a login takes a fraction of a second on the reference machine.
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

Users and tokens follow the rules in [0006](0006-clustering-data.md). If one side of a split removed
a user or revoked a token, it stays removed after the merge. If a user's role was changed on both
sides, the lower role is kept. If the password was changed on both sides, the one from the later
tenure is kept, unless one was a shell reset, which wins.
None of these needs a person to decide, and each is listed in the merge report.

One case does need a person. If a merge would leave no root user at all, the root that was demoted or
removed last stays root, and every page says so until a root user confirms or changes it.

### Audit log

Every write records who made it, from which address, through which node, and which changeset it
produced. Automatic actions such as a safe mode revert are recorded with the system as the author. The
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

1. Which password hash? PBKDF2 is in Go's standard library. Argon2id resists hardware attacks better
   but needs `golang.org/x/crypto` and tens of megabytes for each login, which matters on a Pi 3.
2. Should editors be limited to some zones or some client groups? The proposal says no.
3. Should two-factor authentication be offered for root?
4. Should HTTPS with a self-generated certificate be on by default?
5. How long is the audit log kept, and is it replicated in full or only held by the node that was
   primary?
