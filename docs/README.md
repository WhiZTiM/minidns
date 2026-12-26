# Documentation

- `adr/`: architecture decision records, one decision each. Named `0001-short-title.md`.
- `rfc/`: proposals open for discussion. Named `0001-short-title.md`.
- `dev-doc/`: how the system works and how to work on it. Kept in step with the code.
- `notes/`: informal notes. May be incomplete or out of date.
- `agent-research/`: research findings, with sources. Named `YYYY-MM-DD-001-short-title.md`.
- `agent-plans/`: implementation plans. Named `YYYY-MM-DD-001-short-title.md`.
  A folder named after an RFC number, such as `agent-plans/0009/`, holds that RFC's UI mockups.

Use an RFC while a design is still open, and an ADR once a decision is made. An accepted RFC
usually results in one or more ADRs.

To start an ADR or RFC, copy the `0000-template.md` in its directory and take the next free number.
Accepted ADRs are not rewritten: add a new one and mark the old one as superseded.

In dated names, `001` is a sequence number that restarts each day.
