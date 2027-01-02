# One drawer for details, adding and editing

Status: done. RFC 0009 has not been changed, see the [last section](#what-rfc-0009-would-need).

2027-01-02: the Conflicts page and safe mode, which the rule names as pages, have since been replaced by "Changes
that were not applied" and by a node that only forwards, see [RFC 0009](../rfc/0009-ui-design.md). An item is no
longer locked by a conflict, so "Save" is not disabled for that reason.

The maintainer likes how Blocklists opens an item in a drawer on the right, and wants every page to work
that way. This covers the pages in `ui/svelte`, its components, the [mockups](0009/), their
[screenshots](0009-screenshots/README.md) and the Claude Design artifact.

## The rule

| What | Where |
| --- | --- |
| See, add or edit one item of a list | The drawer, over its list |
| Confirm something that cannot be undone, or that interrupts DNS | A dialog, also over a drawer |
| A place with a list of its own, such as a zone | A page |
| A tool or a decision about many things: Lookup, Conflicts, safe mode, first-run setup | A page |

1. **The row opens the item.** Its first cell is the link (`detailHref`). There is no "Edit" column and no
   form below a row. Below a row stands only what is wrong with it, with at most the action that
   solves it.
2. **"Add …" is the page's button** at the top right and opens an empty drawer.
   Its title is "Add a …", such as "Add a user", and the button stays short: "Add user".
3. **Every drawer reads in the same order:** the kind of item in small type, its name, its state, facts,
   actions on it such as "Update now", the fields, and last the row with "Delete …" on the left and
   "Cancel" and "Save" on the right. Parts that an item does not have are left out.
4. **Every drawer has an address,** so that a reload, a link and Back work. Closing returns to the list, with
   the focus on the row.
5. **Unsaved changes** are asked about before a drawer closes. After saving it closes, and the list shows
   the result.
   "Save" can always be pressed, and without a change it only closes. It is disabled only with a reason, such as a conflict.
6. **Two widths:** 480 px, and 720 px for what does not fit in that. Only a local name needs the second one.
   A person can make them wider at their left edge, and the browser remembers one width for all of them.
7. **On a phone** the drawer fills the screen, with its last row fixed at the bottom.
8. **Without the right to change it,** a person sees the same drawer with the values as text.

## What changes

| Page | Now | Then |
| --- | --- | --- |
| Add a blocklist | A page | Drawer. What happens after saving is one sentence |
| Address of a blocklist | A page | A field in the drawer of the list |
| Add a zone | A page | Drawer over the zones |
| Settings of a zone | A tab | Drawer over its names, opened with "Zone settings" beside "Add name" |
| Add or edit a local name | A page with "Try it" in a second column | Wide drawer over the names. "Try it" is a part that opens, after the answers |
| A node | "…" menu, and text below its row | Drawer with its state, facts and actions |
| Add a node | A page | Drawer, which then shows the steps of joining |
| A setting, for all nodes or for one | A form below its row | Drawer, with the values of the nodes in it |
| A setting under "All settings, by key" | A form below its row | The same drawer |
| Own password | A page | Drawer over Settings |
| Users and tokens | Drawer, opened with "Edit" | Drawer, opened by the row |
| Allowed and blocked names, Health | To be checked against the rule | |

Blocklists, Client groups, Upstreams, the query log and "Why?" follow the rule already.

Old addresses keep working where they still make sense, such as `/local-dns/{zone}/names/{name}`.

## Work

| Who | What |
| --- | --- |
| First builder | `src/ui`, Blocklists, Settings, password, Users and tokens, Allowed and blocked names |
| Second builder | Zones, zone settings, local names, Cluster, nodes, Health |
| Designer | Mockups, screenshots and their README |
| Another session | The dashboard: its page, mockups and screenshots. Nobody here touches them |

## What RFC 0009 would need

- "A node's menu", which sets the weights and allows joining, is now the drawer of the node.
- The rule above, next to "Tables that open a drawer from the right", which it already asks for.
- Zone settings and "Try it" are parts of drawers.

## Known limits

- "Try it" stood beside the answers of a local name. It is now below them and closed at first, so the
  result is not in view while an answer is edited.
- A blocklist that cannot be fetched keeps two actions in its row, "Try again" and "Change the address".
- A new token is shown once at the top of the page and not in a drawer.
