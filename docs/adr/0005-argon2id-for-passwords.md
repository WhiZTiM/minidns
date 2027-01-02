# 0005: Argon2id for password hashes

- Status: Proposed
- Date: 2027-01-02

## Context

minidns stores a password hash for each user, in the `user` item that every node of a cluster holds
([RFC 0013](../rfc/0013-administration.md)). The hashes are also in the journal, in a database saved
after a split, and in backups, so a copy can leak from an SD card that is thrown away. The hash must
be costly to guess at, and still let someone log in within about a second on the smallest boards
that minidns runs on, such as a Raspberry Pi Zero W or a Pi 2. Those have 32-bit processors, for
which Go has no fast implementation of this kind of hash.

This is a DNS server for a home, and not a store of valuable secrets. A hash leaks only with the
database file, a backup or the SD card, and a weak password is then the larger risk.

## Decision

Passwords are hashed with Argon2id, from `golang.org/x/crypto/argon2`.

1. **The parameters are stored with each hash,** in the usual encoded form, so that the cost can be
   raised later. A hash made with lower parameters is replaced at the next successful login.
2. **The default cost is 8 MiB of memory, one pass and one thread.** That is below published
   recommendations, of which the lowest is about 19 MiB and two passes, and about five times
   cheaper to compute. It is to be measured on a Pi Zero W before a release, where a login should
   take under a second.
3. **The cost is a setting,** so that someone with faster nodes can raise it. Every node must be
   able to check a hash, so the cost has to suit the slowest node of a cluster.
4. **One password is hashed at a time on a node.** Together with the limit on login attempts, this
   bounds the memory that logins can use.

`golang.org/x/crypto` becomes a direct dependency. It is already in the module graph as an indirect
one, and is maintained by the Go team.

## Alternatives considered

- **PBKDF2,** now in Go's standard library. No dependency and almost no memory. It is the weakest
  against guessing on graphics cards and custom hardware, which is the attack that a leaked hash
  faces.
- **scrypt.** Also memory hard and in the same module. Its parameters tie memory and time together,
  and Argon2id is what current guidance puts first.
- **bcrypt.** Widely used and in the same module. It is not memory hard, and it ignores what comes
  after the first 72 bytes of a password.

## Consequences

- A leaked hash is more costly to attack than with PBKDF2 at the same login time, also on hardware
  built for it, and less costly than at the recommended settings.
- Each login needs 8 MiB for a moment, and only one runs at a time.
- One more direct dependency to keep current.
- API tokens are not affected. A token is random, and is stored as its SHA-256.
