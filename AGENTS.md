# AGENTS.md

Instructions for any AI coding agent working in this repository, whatever the tool or vendor.

## Project

minidns is a DNS server for homes and homelabs. Its goals are a small footprint, ad blocking,
split-horizon DNS and native clustering. It often runs on small hardware, and when it fails the
whole network appears to be down, so weigh memory use, dependencies and reliability in every change.

## Layout

- `app/`: Go server, and the root of the Go module. See `app/README.md`.
- `ui/`: web UI. The framework is not chosen yet. See `ui/README.md`.
- `docs/`: documentation. `docs/README.md` says what belongs in each directory.

## Before you start

- Read the ADRs in `docs/adr/` that touch your task. Accepted ADRs are binding: to depart from
  one, propose a new ADR rather than quietly working around it.
- Check `docs/agent-plans/` and `docs/agent-research/` for earlier work on the same subject.
- Treat plans, research and notes as a record of their date. Where they disagree with the code,
  trust the code.

## Plans and research

- Write a plan in `docs/agent-plans/` for work that spans several components or sessions. Small
  fixes don't need one.
- Put research worth keeping in `docs/agent-research/`, with links to sources. Separate what you
  verified from what you inferred.
- Name both `YYYY-MM-DD-NNN-short-title.md`, for example `2026-01-31-001-blocklist-loader.md`.
  `NNN` starts at `001` each day, separately in each directory.
- Start a plan with its status (`draft`, `in progress`, `done` or `abandoned`), and keep that
  current so another agent can pick the work up.
- Keep UI mockups and wireframes out of RFCs. An RFC describes the interface in words and links to
  its mockups. Put them in `docs/agent-plans/<RFC number>/`, for example `docs/agent-plans/0009/`.
  Mockups, both wireframes and rendered screens, are made in Claude Design and are not written as
  Markdown. The files in that folder are local copies of the Claude Design artifacts, saved so
  that they open offline in a browser. Update the copy when the design changes.
- Use Mermaid for diagrams in Markdown. GitHub renders it. Pick the kind that fits: C4 context and
  container diagrams for structure, sequence diagrams for exchanges, state or flow diagrams for
  decisions.

## Decisions

Don't settle a significant choice only in code. New core dependencies, storage formats, protocols,
the clustering design and the UI framework each need an ADR, or an RFC first if the design is
still open. Leave an ADR as `Proposed` until a maintainer accepts it.

## Code

- Follow the [code standards](docs/dev-doc/CODE_STANDARDS.md).
- Run Go commands from `app/`. Before finishing a Go change, run `gofmt -l .`, `go vet ./...` and
  `go test -race ./...`.
- Prefer the standard library. Justify each new dependency in the change description.
- Add tests with behaviour changes. Tests must not depend on public DNS or internet access, or
  need privileged ports such as 53.
- Treat DNS packets, blocklists and cluster messages as untrusted input: bound sizes, and never
  panic on malformed data.
- Update `docs/dev-doc/` when a change makes it wrong.

## Working rules

- Keep changes focused, and leave unrelated edits in the working tree alone.
- Never commit secrets, real DNS query logs or details of someone's home network. Use the
  reserved documentation ranges and names (`192.0.2.0/24`, `2001:db8::/32`, `example.com`).
- Report which checks you ran and which you could not.
- Only this file addresses agents. Write all other documentation for any contributor.
- Keep shared instructions here, not in tool-specific files. If a tool needs its own file, make
  it a pointer to this one.
