# Bring the other mockups to the new dashboard design

Status: done. All mockups were redrawn on 2026-12-30, and [pictures of them](0009-screenshots/README.md)
were added. The wireframes and the RFCs were left as they are: the owner still has to decide on them.
The questions below were answered as recommended for now. The rest of this file is the plan as written.

2027-01-02: the designs behind two of the pages have since been replaced. Conflicts is now "Changes
that were not applied", and safe mode is a node that only forwards after three failed starts. See
"Changes that were not applied" and "Health and safe mode" in [RFC 0009](../rfc/0009-ui-design.md).
Choosing clients and deleting a client group that is in use changed there too.

The dashboard mockups in [0009](0009/index.html) have a new design, described in its
[specification](0009/mockups/light-dashboard-specification.dc.html). The other 28 screens of each
theme (the shell and 27 pages) still have the old one. This plan is about the mockups, not about
building the UI.

## First, what every page shares

- Redraw the shell board: its banners and open status control still use tinted boxes and coloured
  text.
- Add one "Parts" board: fields, selects, client picker, tabs, buttons with a disabled reason, save
  states.
- On the same board: drawer, delete dialogs, filter bar with chips, wizard step, long table.
- Also there: loading, empty, failed and partial states, so that no page invents its own.
- Make the five steps of a query one part. The query log, Lookup and record editor each draw them
  differently today.
- Generate all boards from one source, as for the dashboard, so that they cannot drift apart.

## Pages, in this order

- Batch 1, "why is it blocked" (4, MVP): Lookup, Blocklists, Add blocklist, Allowed and blocked.
- Batch 2, first run and names (9, completes the MVP): Setup 1 to 4, Zones, Add zone, Names in a
  zone, simple record editor, Upstreams.
- Batch 3, activity and answers by client (7, v1): Query log, Client groups, Routing rules, and the
  record editor's answers, public name, helpers and phone screens.
- Batch 4, administration (4, v1): Settings, Users, Health, Safe mode.
- Batch 5, cluster (3, v2 and v3): Cluster nodes, Add node, Conflicts.

## Pages to rethink, not only restyle

- Lookup: open with a sentence that gives the answer, like the dashboard, with the steps below it.
- Query log: use the same "Why?" drawer as the dashboard.
- Record editor, answers by client: replace the cards inside cards with one ordered list.
- Upstreams: one table grouped by headings, instead of a card and a table for each group.
- Settings: values for one node open as a row, not as a box in a box.
- Cluster: reuse the dashboard's node list, and lead with "If pi-1 fails, pi-2 takes over".
- Setup: add the setup code that RFC 0009 requires first. "Setup done" repeats the dashboard's
  fresh-install state.

## Light, dark, phone, wireframes

- Design light first. Generate dark from the same source, and check it by eye where colour carries
  meaning.
- Draw empty, error and similar states in light only, unless dark differs by more than its colours.
- Add phone screens for Lookup, the query log with "Why?", Blocklists and Setup. The rest follow the
  written rules.
- Remove the 30 wireframes after batch 2: they contradict the new design, and the RFC and mockups
  cover them.

## RFC changes

- RFC 0009, once the Parts board is approved: the visual approach, the dashboard, the status control
  and the 11 other places where the new dashboard departs from it.
- RFC 0008: recent blocks for the asking device, counts by how a query was answered, and the pause
  state.

## Where the owner decides

- After the shell and Parts board: approve the look of the shared parts. No page starts before this.
- After batch 2: the MVP set is complete. Decide on the wireframes.
- After batch 3: accept or reject the new record editor, the riskiest change, before batches 4 and 5
  copy it.

## Questions for the owner

- May the dashboard show names blocked for the device that is looking? Recommended: yes, it is the
  point of the page.
- What does "pause blocking" cover? Recommended: all nodes, for editors and above, with an end time
  by default.
- Should "Setup done" merge into the dashboard's fresh-install state? Recommended: yes, one screen
  less.
- Remove the wireframes after batch 2? Recommended: yes.
- The mockup artifact is public. Is that intended? Recommended: fine to leave, since it holds only
  example data.
