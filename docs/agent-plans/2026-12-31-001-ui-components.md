# The components of the web UI

Status: done. What remains: checks by hand with VoiceOver and on a phone. The pages are in
[their own plan](2026-12-31-002-ui-pages.md). Properties are in the files, and here is only the behaviour.

2027-01-02: two things here have since been replaced by [RFC 0009](../rfc/0009-ui-design.md). The ClientPicker
no longer offers a typed address "As typed": a rule names client groups only, and the field finds a group or
makes one in place ("Choosing clients"). The Conflicts page, for which Comparison was considered, is now "Changes
that were not applied", with boards named `not-applied*`. The work that follows is in
[the plan of the pages](2026-12-31-002-ui-pages.md#behind-the-rfcs).

This plan describes the shared components of the web UI: what each is for, its properties and its
behaviour. The look comes from the [mockups](0009/index.html), which are easiest to read as
[pictures](0009-screenshots/README.md). Behaviour comes from [RFC 0009](../rfc/0009-ui-design.md) and
the framework from [ADR 0001](../adr/0001-svelte-for-the-web-ui.md).

Boards are named without their theme: `blocklists-list` is
`0009/mockups/light-blocklists-list.dc.html`.

## Decided by the maintainer

On 2026-12-31. The left side is their answer, the right side is how this plan reads it.

| Answer | Here |
| --- | --- |
| "Most things should also show in phone view, (we can hide them in some more options, or popup to keep it cleaner)." | Nothing is dropped on a phone. [Table](#table) and [Page](#page) move what does not fit behind one tap |
| "This will change we will have a simple rule system too to apply to groups, including concept of schedules in future." (who a blocklist applies to) | That choice is a part of the Blocklists page, made of ordinary parts, and is expected to change. The library has nothing for it |
| "Yes, but that's only in advanced mode, so largely optional. Its something user can decide on" (one "Why?" drawer with the five steps and the form) | One drawer for the dashboard and the query log. The form is always visible. The steps are in a Disclosure, closed at first, and the browser remembers it if somebody opens it. RFC 0009 rejects an "advanced mode" because hidden settings still have an effect. This hides an explanation and no setting |
| "Yes" (Playwright, for development only) | `@playwright/test` |
| "Prefer our own list/style" (the open list of a select) | [Select](#select) opens our own list |

## Overview

There are 27 shared components: 24 in `src/ui/`, which know nothing about DNS, and 3 in `src/dns/`,
which do. `src/dns/` also holds the "Why?" drawer, which is assembled from the others.

| Component | Purpose | Used on | Built on |
| --- | --- | --- | --- |
| **Frame** | | | |
| [Page](#page) | Title row, path, tabs and the space between sections | Every page but the dashboard | HTML |
| [Section](#section) | A heading with what belongs to it | 16 pages | HTML |
| [Disclosure](#disclosure) | Closed options, with a line that says what is set | `lookup`, the drawer of a blocklist, `cluster`, `record-*` | `details` |
| **Reading** | | | |
| [Verdict](#verdict) | The answer as a sentence, before the detail | 12 pages | HTML |
| [Status](#status-and-mark) | A mark and words | Nearly every page | HTML |
| [Mark](#status-and-mark) | The shape alone, where the words stand apart | Dashboard, top bar | SVG |
| [Table](#table) | Rows of data. Rows of a few lines on a phone | 17 pages | `table` |
| [EmptyState](#emptystate) | Nothing to show yet, nothing found, or failed | 6 pages, and every failed part | HTML |
| [LoadingRows](#loadingrows) | Placeholders of the right size | Every page while it loads | HTML |
| [ProgressSteps](#progresssteps) | Named steps that take time | `blocklists-adding`, `node-add-*`, `setup-1-join`, `setup-4` | `ol` |
| [Comparison](#comparison), not needed | Versions side by side | `conflicts*`, `record-answers-conflict` | `table` |
| [CopyText](#copytext) | Something to copy exactly | `cluster-off`, `node-add-failed`, `setup-1-join`, `users-token` | HTML |
| **Controls** | | | |
| [Button](#button) | An action, or a link that looks like one | Every page | `button`, `a` |
| [Menu](#menu) | Actions under a button | `record-simple-advanced`, account, "Pause blocking" | Bits UI |
| [Form](#form) | Spacing, last row, save state and saving | 13 pages, in the page or in a drawer | `form` |
| [TextField](#textfield) | One line of text, a password or a search | 14 pages | `input` |
| [Select](#select) | One of many | 9 pages | Bits UI |
| [MultiSelect](#multiselect) | Some or all of a few things | Health | Bits UI |
| [Checkbox](#checkbox) | On or off | `blocklist-add`, `blocklists-list`, `query-log`, `setup-1` | `input` |
| [RadioGroup](#radiogroup) | One of two to five fixed things | 11 pages | `fieldset` |
| [Combobox](#combobox) | A field with suggestions, with or without chips | Search, `lookup`, `query-log`, ClientPicker | Bits UI |
| **Over the page** | | | |
| [Drawer](#drawer) | One item of a list: see, add or edit it | Every page with a list | Bits UI |
| [Dialog](#dialog) | A question that must be answered | `client-groups-in-use`, `cluster-remove`, `conflicts-confirm`, `users-demote`, `zone-delete` | Bits UI |
| [Toasts](#toasts) | A message after a change, with "Undo" | `allowed-names-removed`, `blocklists-off` | HTML |
| Swatch | The colour before a word in a chart or its legend | Dashboard, health | HTML |
| [Icon](#icon) | The 13 drawn icons, and 13 from Lucide for the menus | Inside the parts above | SVG |
| **`src/dns/`** | | | |
| [ClientPicker](#clientpicker) | Groups, devices, addresses and ranges | `client-groups-group`, `record-*`, `routing-rules-rule` | Combobox |
| [QuerySteps](#querysteps) | The five steps of a query | `lookup*`, `query-log-why`, dashboard | `ol` |
| [AllowOrBlockForm](#alloworblockform) | Decide one name by hand | `lookup-blocked`, `query-log-why` | Fields and Button |

### What needs no component

Plain HTML with the base style:

- Headings, paragraphs and links. A link in text is underlined. `<a class="quiet">` is a name or a
  number that leads to detail, underlined on hover only.
- Names, addresses and keys: `<code>`, in monospace at 0.93 of the text around it (13 px in 14).
- Label and value pairs: `<dl class="facts">` with a `div` around each pair.
- Lists with lines between the rows: `<ul class="rows">`.
- Text: `class="small"` (13 px), `secondary`, `caption`. `only-phone` and `only-wide` show a word on one
  layout only.

### What stays with its page

| Part | Where |
| --- | --- |
| Shell, navigation, top bar, search, banner, phone menu | `src/shell/`: placed once, around every page |
| Frame around the page | `src/shell/Shell.svelte`: the sidebar and the bar at the top have one colour, and the page lies in them with a round corner of 24 px where they meet. On a phone there is only the bar, without the corner |
| Collapsed sidebar | `src/shell/`: 57 px instead of 208, with icons that stay in their place. Tooltips from Bits UI name them, also on focus. Below 1000 px it starts collapsed, and what somebody chooses is kept in the browser |
| Status control and its panel | `src/shell/`. A button with `aria-expanded` and a panel after it, closed by Escape or a click outside. It holds text and links and is not a menu, so it needs no Bits UI |
| Signing in again over a form | `src/shell/`, from Modal and Form: it is a form, where Enter submits |
| Who a blocklist applies to | `pages/blocklists/` |
| Setup frame and step heading | `pages/setup/` |
| Ordered answers and "Try it" | `pages/record/`. The three `record-*` boards are one wide drawer, and "Try it" is a [Disclosure](#disclosure) in it, after the answers. Reordering, its keys and its announcements are written and tested there |
| "New group" inside the client picker | Part of ClientPicker |
| Chart, answer bar, device panel, node list | `pages/dashboard/` |
| Line chart with its legend, roles of the nodes over time, reading of a moment | `pages/health/charts/` |
| Values on each node, in the drawer of a setting | `pages/settings/` |

## Layout

A page has almost no CSS of its own. Each space has one owner:

| Space | Size | Owner |
| --- | --- | --- |
| Beside a page, its bar and its banners | 32, on a phone 16. The content is 1200 wide at most, and in the middle of a wide screen | `--page-edge` in `tokens.css` |
| Between sections | 48, on a phone 32 | `main` in `base.css`, for Page and the dashboard |
| Heading to content | 12, under a quiet heading 4 | Section |
| Between sections with a line between them | 32 on both sides of the line | `class="sections"`, for the charts |
| Between the parts of a section | 24 | `class="stack"` |
| Between things that work together: fields, or a filter and its table | 16 | Form, or `class="related"` |
| Between lines that belong together | 8 | `class="lines"` |
| Buttons side by side | 8 | `class="row"`, or `wide-buttons` to share the width on a phone |
| Fields side by side, with a button after them | 16 | `class="field-row"` |
| Main column and a 320 px side column, 48 apart, one column below 1120 px | | `class="columns"` |

These classes are in `base.css`. They are not components because they have no behaviour and no state. No component has an outer margin.

In a `field-row` fields share the width. They line up at the top, so an error under one does not move the
others, and the button after them lines up with the inputs. Fields that keep their own width and a line for
each field on a phone come with the first page that needs them (`lookup-phone`).

## Tokens

`src/ui/tokens.css` has the colours, type, gaps, radii and layers, with what each is for. Values are from
[the specification](0009/mockups/light-dashboard-specification.dc.html).

- Each colour is written once, as `light-dark(#fbfbf9, #151716)`. The theme is then only the `color-scheme`
  of an element, so the gallery can show both on one page.
- Sizes of type, and heights that hold text, are in `rem`, so they follow the font size set in the browser.
  Spaces are in `px`.
- Fields have text of 16 px on a phone, which keeps it from zooming in.
- `--series-1` to `--series-7` are only for the lines of a chart, in this order. A node keeps its colour when others
  are hidden. The legend always has the name and the value, so that nobody needs the colour alone.
- Spaces inside a component are written as numbers from the mockups' scale: 2, 4, 6, 8, 10, 12, 16, 20, 24.

**Breakpoints** are 768 and 1120, and 1000 for tables. CSS cannot read a property in a media query,
so they are written as numbers. `src/ui/isPhone.ts` has the first one for scripts.

**Motion.** The drawer moves 16 px and fades in within 160 ms, with its scrim. The sidebar changes its
width in 160 ms, and its words fade in 100 ms. Both happen at once if the system asks for reduced motion.
There are no other transitions and no spinners.

**Hover, press and focus** change at once, and look like this everywhere:

| Control | Hover | Pressed |
| --- | --- | --- |
| Link in text, Button `link` | Underline from 1 px `--line-control` to 2 px `--text` | As hover |
| Quiet link | Underline of 1 px | As hover |
| Button `plain`, `borderless`, Select, chip "×" | `--hover` behind it | `--line-strong` behind it |
| Button `primary` | Opacity 0.86 | 0.72 |
| Navigation item, table row, item of a list | `--hover` behind it | As hover |
| Field, checkbox, radio button | No change | No change |

- Focus from the keyboard is a line of 2 px in `--focus`, 2 px outside, with a radius of 4. For a field
  with chips it surrounds the whole field. In an open list the current item has the hover colour.
- Disabled: `--text-caption` with a border of `--line-strong`, and no hover.

## Conventions

**Rules**

1. A state change never recreates a control.
2. A component passes on every attribute that its type accepts, or its type leaves it out.
3. Our handlers go through the component of Bits UI, which merges them with its own.
4. No `= false`.
5. Order in a script: types, properties, constants, state, derived, effects, functions. `function`, not
   arrow constants.
6. Heights that hold text in `rem` or as `min-height`, spaces in `px`.
7. What only a background or shadow shows also has an outline or border in forced colours.
8. A message that appears on leaving a field does not move what is being clicked.
9. Close first, then call the page's callback.
10. Ids and keys are unique in the whole list.
11. Tests look inside their own specimen, without `.first()`.

**Properties**

- A native attribute keeps its native name and meaning: `value`, `checked`, `disabled`, `href`, `size`.
- Our own booleans read as questions: `isName`, `hasChanges`, `canMakeGroup`. All are false if left out.
- `look` is for appearance, `kind` for meaning.
- The words on something have the same name everywhere: `title` for a heading, `label` for a field or an
  accessible name, `hint`, `error`, `summary`.
- `isName` sets a value in monospace, because it is a name or an address.

**String or snippet.** The body of a component is `children`. Other text is `Content`:

```ts
type Content = string | Snippet
```

Use a string unless the text contains a link or `<code>`. Labels and titles that are also read out as an
accessible name are strings only. Inside an array, `Content` is only for entries written by hand, such as
the options of a RadioGroup. For data from the API the component takes one snippet, which gets the entry.

**Actions** that a component draws itself have one type, for Page, Menu, Form, Dialog and Table:

```ts
type Action = { text: string; disabled?: boolean | string }    // a string is the reason
  & ({ href: string; onChoose?: never } | { onChoose: () => void; href?: never })
```

**Events.** Native events are passed on under their native names, such as `onclick`. Our own are
callbacks with a capital: `onChoose`, `onClose`, `onSubmit`. Values that a person edits are bindable.

**Attributes.** Button, TextField, Checkbox and Combobox pass on the native attributes that their type
accepts, such as `name`, `autocomplete` and `inputmode`. `id` and `aria-describedby` belong to the field
itself. Select takes `name` and `disabled`. Other components take only their own properties.
No component accepts `class` or `style`. If a page needs another look, the component or the design is
missing something.

**Label, hint and error.** `FieldFrame` draws them for every field, and `FieldNotes` the last two also for a
RadioGroup. Both are internal.

- The label is a `label` for the control, or names the group of a RadioGroup.
- The error comes first and then the hint, both named by `aria-describedby`. An error sets
  `aria-invalid`, and has a square mark, heavy text and a 2 px border. It is never red text.
- `isLabelHidden`, on every field, keeps the label for screen readers only.

**Focus is never lost.** When a drawer or dialog closes, the focus returns to what opened it. If that is
gone, or Safari did not focus it on a click, a drawer gives it to the row whose `detailHref` is the address of
the drawer, also after a reload. Otherwise it goes to the `h1` of the page (`tabindex="-1"`). After a row
is removed, Table moves the focus to the same control in the next row, or the previous one, and to the `h1`
when no row is left.

**Class names.** Svelte scopes them. The earlier trouble with Bits UI came from letting it render the
elements. We always use its `child` snippet, so that the element stands in our file and its class is
scoped like any other. One style crosses files on purpose: `list.css`, the one look of the open list of
Menu, Select, MultiSelect and Combobox.

**Bits UI** is imported in five files only: `Modal.svelte` (internal, under Drawer, Dialog, the phone menu
and signing in again), `Menu.svelte`, `Select.svelte`, `MultiSelect.svelte` and `Combobox.svelte`. Lists and
dialogs stay where they are in the document. A list is placed with `position: fixed`, so that a drawer does not cut
it off.
This fails inside an element with `transform`, `filter` or `container-type`: a drawer and what is around it
have none once it is open.

**Inside a Modal** headings are one level lower and the last row of a Form is at the bottom. Modal says so
through a Svelte context that Section, Verdict and Form read. A page does nothing for it.

**Folders and imports**

```text
ui/svelte/
  gallery/           index.html and the gallery. Not part of the build
  tests/             Tests that run in a browser
  src/
    ui/              Shared parts, tokens.css, base.css and list.css
    dns/             Shared parts that know about clients and queries
    shell/           Around every page
    pages/<page>/    One folder for each page, with the parts that only it uses
```

`import Button from '../../ui/Button.svelte'`: one component in one file, with relative paths. There is
no index file and no alias. `ui/` imports only from itself, `dns/` from `ui/`, and pages from both. Pages are
listed with their addresses in `src/routes.ts`.

## Components in `src/ui/`

### Page

- Renders `main` with the `h1`. Tabs are links in a `nav`, because each has its own address, and the
  current one has `aria-current="page"`.
- On a phone the buttons move under the title. The primary one, or the only one, fills the width. The
  others go into a "…" Menu beside it. `choice` keeps its own width, and tabs scroll sideways.
- `isReadOnly` adds "You can look at this but not change it." for a role that may only read. The page leaves
  its actions out.

### Section

Its `h2` is an `h3` inside a drawer or dialog. The space around it belongs to the page.

### Disclosure

Native `details` and `summary`: the browser brings the keys, the state for screen readers and finding
text inside. Two in a row share one line. The whole row is the target.

### Verdict

Not a live region. A page that replaces its verdict while someone waits puts it in a `role="status"`.

### Status and Mark

Circle, triangle, square and an indigo square. The mark is hidden from screen readers and the words carry
the state. Status takes the size of the text around it, so a caveat is a Status in small text:

```svelte
<p class="small"><Status kind="warn">These numbers cover pi-1 and pi-2 only.</Status></p>
```

With `isMarkLast` the mark follows the words, for a column where the other words have no mark.

### Table

- Rows, or groups of rows with a title, a note and a link. A rounded frame surrounds the rows, with a light fill behind the column and group titles. On a phone
  and in a drawer there is no frame. Below the table is what is shown ("The 20 newest.") and a button for more.
- The column with `phone: 'title'` names the row (`th scope="row"`). Every closed row is one line and
  36 px high, line included. `tests/rows.spec.ts` measures this. Give a cell few words and its column enough
  width. What still does not fit ends in "…", and is in full in the drawer or in the opened row. A row that
  has neither wraps, so that nothing is lost.
- **More than a line** goes behind an arrow: a column says with `opened` what it adds under the row, and
  `canOpen` says which rows have more to show. The arrow stands after the words of the last such column. A
  row has at most one, is closed at first, and keeps its mark and its bold words when closed. Several values
  are the first one and "+3 more" (`AndMore`).
- The arrow is a button named "More about Trackers", with `aria-expanded`. It and the words beside it open the
  row, the rest of the row opens the drawer. The opened part is a row of its own under it, in the same columns.
- With `detailHref` the title is a quiet link to it, and a click anywhere in the row clicks that link, at
  every width. A click with Ctrl or Cmd, or the middle button, opens a new tab (in Firefox the middle button only does so on the link). A link, a button or
  selecting text in the row does nothing else. Only a row that opens something fills on hover, up to the frame, or 8 px beyond its text without one.
- There is one action column: a Button, or a Menu if there are several actions.
- A page writes each cell as a snippet and names it in `columns`. A column without `phone` does not
  compile.
- An empty list is not the table's business. The page shows an EmptyState in its place.

**Below 1000 px** the same table is laid out again with CSS, and explicit table roles keep its meaning for
screen readers. Words wrap there, and rows may differ in height.

- Columns go to `title` and `title-end`, `second` and `second-end`, or `third`: the start and the end of up
  to three lines. The action stands at the end of the last line, and stays visible.
- **`more` is one tap on the row away.** With `detailHref` the drawer or page must show these columns.
  Without it, a chevron at the end of the first line opens them under the row, each with its title. Table
  does both from the columns. A row with the arrow has no chevron: the arrow opens these columns too.
- The chevron is a button named "More about cdn.example.net", with `aria-expanded`. Closed columns are
  hidden from screen readers too, and open ones are ordinary cells of the row.
- **Which to choose:** what tells rows apart or needs attention stays, in at most three lines. The rest is
  `more`. A single action such as "Remove" stays. A "…" menu is `more`, or it stands under the chevron
  and looks like a second one.

The widest tables:

| Table | In the row | `more` | A tap opens |
| --- | --- | --- | --- |
| `query-log` | Name, time, result, client | Took | The "Why?" drawer |
| `allowed-names` | Name, asked, covers, for | Added | The drawer |
| `cluster` | Node, role, health | Could it become primary, version | The drawer of the node |
| `settings` | Setting, value, comes from | Otherwise, on the nodes | The drawer |
| `users` | User, role, last signed in | None | The drawer |

### EmptyState

Without a `kind` there is nothing yet, and the action is the next thing to do: a primary button. `filtered`
means that nothing was found, and `failed` has the square mark and is a `role="status"`.

### LoadingRows

Still grey bars, one for each row of 36 px, shown after 200 ms so that a fast answer does not flash.
`aria-busy`, with the name "Loading". The sentence after 5 seconds is a `role="status"`. Table uses it by
itself. A refresh keeps the old rows, so nobody sees it twice.

### ProgressSteps

"Done", "Now" and "Failed" stand at the end of the line as words. The step that is under way is announced
politely when it changes, and its detail is not, because it may count.

### Comparison

Two or more versions of the same thing side by side: a table with a column for each side and rows in groups.

- In `conflicts` one side is kept for each group or for all together, with radio buttons that are named
  after their group and side. A value that will be discarded is struck through and marked with `del`.
- On a phone the sides of a row stand one above the other, each with its name. No board shows that. RFC 0009
  asks for it.

It is not built. `record-answers-conflict` and the Conflicts page are made with a [Table](#table), and that is
enough.

### CopyText

The button says "Copied" to screen readers and shows a check for 2 seconds. Without HTTPS browsers offer
no clipboard, and minidns is often opened without it, so the button then selects the text.

### Button

- Text that takes more than one line is centred. Buttons in `.wide-buttons` stand below each other on a phone when
  they do not fit beside each other.
- `type` is `button` unless given. `link` is for "Edit", "Remove" and "Try again".
- `kind="danger"` is red, for what deletes something or takes it away from someone and has no Undo: light red where
  it opens the question, and solid (`primary`) in the question itself. "Remove name" has an Undo and stays plain.
- `kind="accent"` is blue, the colour of what was blocked, for a special action: at most one on a page. Today that is
  "Pause ad blocking?", which becomes the solid "Resume ad blocking".
- A disabled button uses `aria-disabled` and ignores clicks, so it keeps the focus and its reason can be
  read (`aria-describedby`). An action the role never has is left out by the page.
- There is no busy state: the page disables the button and says "Saving…" beside it.
- On a phone it is 44 px high. A `link` keeps its size but takes taps on 44 px.

### Menu

```svelte
<Menu icon="more" look="borderless" aria-label="Actions for pi-2" {items} />
<Menu {items}>Pause blocking</Menu>
```

- `look="link"` is for a menu in a row, such as "Add to a group".
- A button with text gets a chevron. `detail` says what the action costs: "for 10 minutes". For a disabled
  item the reason takes its place, and the arrow keys still reach it.
- `icon` puts an icon before the text of an item. Only the account menu has them.
- Bits UI brings the keys, typing to find, Escape, and a place on the screen that fits.

### Form

- Owns the last row: `other`, then the save state, Cancel and the primary button. In a Drawer the row
  sits at the bottom, with "Delete list" at the left.
- `save` has the words of the parts board, and `text` replaces them: "Saved. Watching DNS for 60
  seconds." It is a `role="status"`. While `saving`, the button is disabled. When `refused`, the focus
  moves to the first field with an error, if there is one.
- Ctrl+Enter and Cmd+Enter submit. While the button is disabled, no key does. The browser's own validation
  messages are off.
- On a phone the summary and the two buttons stay at the bottom of the screen, and `other` stands above
  them at the end of the form.
- `isReadOnly` shows a drawer to a role that may not change it: each field shows its value as text, by
  `FieldValue` (internal), a password shows nothing, and the last row is left out. Form tells the fields through a
  Svelte context, so a page does nothing for it.
- The form does not know about requests. Sending, trying again and `Idempotency-Key` belong to the code
  that calls the API.

### TextField

`password` adds "Show" inside the field (`setup-1`), a button with `aria-pressed`. `search` adds the search
icon, and is the filter of `allowed-names` and `settings-keys`, which suggest nothing. Spelling and capital
letters are not corrected in a name.

### Select

- Looks like a field with a chevron, and opens the list drawn on `parts`: the current option is heavy with a
  check. Rows are 32 px high, on a phone 44.
- Bits UI brings the keys, typing to find, the roles and the form value. The button has
  `role="combobox"`, so that its name is the label and its value. A click on the label focuses it, and in
  Safari also opens the list.
- The native element cannot have our list yet: Firefox does not support `appearance: base-select`.

### MultiSelect

- For a choice about a whole page, such as the nodes in the charts. It looks like a compact Select, and its
  list has a box in front of each option and stays open.
- All is the first option and the start. The first other option that is chosen replaces it, and without any
  option all is chosen again, so a page never has nothing to show.

### Checkbox

With a hint under its label.

### RadioGroup

This and Checkbox use native inputs with `accent-color`. The label is part of the target, which is 44 px high on a phone.

### Combobox

- The page decides what is suggested, for what was typed. The component only shows it, so an address "as
  typed" is an ordinary suggestion.
- Keys: typing, a click and the down arrow open the list. The arrows move, Enter chooses, Tab leaves.
  Escape closes the list first and only then the drawer around it. With an empty field, Backspace removes
  the last chip.
- With chips, a choice becomes a chip and the field is empty and keeps the focus. Without them the page puts
  the choice into `text`. After removing a chip the focus goes back to the field. "Added Guests" and
  "Removed Guests" are announced. The "×" of a chip takes clicks on 24 px.
- It is also the filter of the query log: the search icon, a chip for each condition, and "Clear" if there
  is `onClear`, at the end of the field. The page keeps the conditions in its address.
- The list closes after a choice, or a second Enter would choose the next entry.
- On a phone the list is as wide as the field, and its rows are 44 px high.
- Bits UI handles the list, the focus and `aria-activedescendant`. Three things are ours: chips stand beside
  the input, the list is anchored to the whole field, and our `text` replaces the value of Bits UI, which
  would write the chosen label into the field. The list does not open on focus, or it would open again when
  a dialog above it closes.

### Drawer

- It is open while it exists: `{#if openList}<Drawer …>{/if}`. So the page never needs an open drawer
  without data, and the drawer needs no `isOpen`.
- Closed by its button, Escape or a click on the scrim. With `hasChanges` it shows "Discard your changes
  to TV telemetry?" and calls `onClose` only after a yes.
- Focus moves in and stays in. The page behind does not scroll.
- 480 px wide, or 720 with `isWide` for what does not fit in that. 24 between parts. On a phone it fills the screen.
- Its left edge can be dragged to make it wider, or moved with the arrow keys. The browser remembers one width for all
  drawers (`drawer-width` in localStorage). A drawer is never narrower than its usual width, and leaves 240 px of the
  page in sight. A double click on the edge brings the usual width back. A phone has no such edge.
- The last row belongs to the Form inside. A drawer without a form gives its buttons as `lastRow`, which stays at
  the bottom in the same way.
- A drawer with a `kicker` shows an item, and is asked about by its title. Without one it adds something, and the
  question is "Discard your changes?".

### Dialog

- `role="alertdialog"`. Open while it exists, like Drawer. A click on the scrim does nothing.
- The focus starts on the safe button. The reason of a disabled action stands above the buttons.
- It may lie over a drawer. Escape closes the top one only.
- The four levels of RFC 0009 are a toast, a title, a list as children, and `nameToType`.
- On a phone it keeps 16 px from the edges, as drawn.

### Toasts

`<Toasts />` goes into the shell once, with the first page that shows a message. A new toast replaces the old one. It is a `role="status"` and stays 8
seconds. One with "Undo" stays until its "Close" button is used, another one comes or the page is left. It
sits at the bottom left, and on a phone above the search field.

### Icon

The icons of the generator, without "plus", which no board uses, and the few of
[Lucide](https://lucide.dev) that stand in the sidebar and the account menu. They are copied into
`Icon.svelte`, so Lucide is not a dependency. Its licence has to go with every copy, so it is in
`public/icons-license.txt`, which the build puts beside the UI.

## Components in `src/dns/`

### ClientPicker

- Suggests "Groups", "Seen recently" and, if an address or a range is typed, "As typed" with the number
  of addresses. If a group has exactly that range, the group comes first: "The same as the group Guests".
- "New group" opens name and addresses under the field, with a line at the left, so that what is chosen
  stays in view. "Use this group", or Enter in one of its fields, adds a chip and creates nothing: the page sends the new group when it saves.
- `src/dns/addresses.ts` reads and normalises IPv4 and IPv6 prefixes and counts addresses. It does not
  decide which client matches a rule. The server does.
- Text that was typed and not chosen is an error when the field is left, also if it is a valid address.
  Otherwise it would be lost in silence. `hasUnchosenText` tells the form around it, which then is not saved.

### QuerySteps

An ordered list of the five steps. It writes the sentences and links itself, so that they are the same in
Lookup and in the "Why?" drawer. "decided here" is written out, and a skipped step says "Not reached" or
"Not asked", so that neither depends on its look.

In the "Why?" drawer the steps are in a Disclosure, "How minidns decided". Closed, it says which step
decided: "Step 4 of 5". The verdict above it already gives the reason in a sentence. In Lookup they are
always visible, because showing them is what the page is for.

### AllowOrBlockForm

For a name that is known already. Adding one is a Form of the page `allowed-names`. An allowed name starts as this name only, a blocked one with every name
below it.

## Gallery

`ui/svelte/gallery/index.html`, served by `npm run dev` at `/gallery/`. The build starts from the root
`index.html` alone, so the gallery cannot reach the binary, and a test checks that.

- One section for each component, with its states. A button switches the theme, and narrowing the window
  shows the phone.
- Whole pages are not in it. They are the pages themselves.
- Example data only, with the reserved names and addresses.

## Tests

**One new development dependency: `@playwright/test`.** It installs two more packages, ships nothing to
the browser, and downloads its browsers once. Tests then run without the internet, against the gallery and the
pages.

They run in Chromium and WebKit. Firefox runs when asked for, and before a release.

| Tested | Not tested |
| --- | --- |
| Combobox and ClientPicker with keys alone: groups, addresses, ranges, chips, new group | Colours and spacing, which the gallery shows |
| Select and Menu with keys alone, and Select inside a drawer: name, typing to find, form value | What the browser does by itself: checkbox, `details` |
| Drawer and Dialog: Escape by layer, unsaved changes, typed name, a dialog over a drawer | Each property of each component |
| Focus: back to the opener, and to the `h1` after the item is deleted | |
| Table at 390 px: roles, no sideways scrolling, the row's tap, the columns behind it, the action | |
| Rows: 36 px high on every page and in its example states; the arrow with mouse and keys | |
| Form: shortcuts, nothing sent while disabled, focus on the first error | |
| `addresses.ts`: valid, invalid and very long input | |
| No error under the strict content security policy, and no gallery in the build | |

Screen readers are checked by hand: VoiceOver with Safari for the client picker, Select, the table on a
phone, the drawer and the record editor. An automated accessibility check (axe) would be one more package
and is left out for now.

## Order of work

Done:

1. Tokens, base style, gallery, Playwright.
2. The two risks: Combobox and ClientPicker, and the phone layout of Table. Bits UI had no fault that needed
   the fallback of the ADR.
3. Drawer, Dialog, Menu, Select, Toasts.
4. Form, TextField, Checkbox, RadioGroup, Disclosure.
5. The rest of Table, with Page, Section, Verdict, Status, EmptyState and LoadingRows, tried by building
   Blocklists with its drawer in the gallery. Who a list applies to does not count for that, as it will
   change.
6. QuerySteps, AllowOrBlockForm, the "Why?" drawer, ProgressSteps, CopyText.
7. The dashboard uses the parts, with `src/shell/` around it.

Left:

- The parts by hand with VoiceOver and on a real phone.

## Where the sources disagree

What this plan does, besides what the maintainer decided:

| Subject | Difference | Here |
| --- | --- | --- |
| Name in the query log | Leads to Lookup on a wide screen and to "Why?" on a phone | "Why?" at both. The drawer links to Lookup |
| "Undo" | The boards let it go after 8 seconds | It stays until closed |
| Client in Lookup and "Try it" | RFC 0009 asks for suggestions. The boards show a plain field | Suggestions |
| Phone menu | The dashboard specification opens the sidebar over the page. The shell board fills the screen | The shell board |
| Space under the title | 24 in Lookup and 48 elsewhere. Tabs are 16, 24 or 48 below the title | 48, and tabs 16 |
| Second line under a state | Starts at the mark in `blocklists`, at the words elsewhere | At the words |
| Row height | 36, or 37 in tables with groups | 36 |
| "Last 24 hours" | Heavier than every other select | The same as the others |
| Deleting a name on a phone | A link. A button elsewhere | A button |
| Reordering by dragging | In RFC 0009, on no board | Buttons and Alt+Up, Alt+Down first |
| Nodes on a phone | The dashboard board has the role beside the name | At the end of the second line, as Table places it |
| Table on a phone | RFC 0009 says cards. The boards show rows with lines | The boards |

No board shows how zones, upstreams, client groups, settings, users, health, the cluster or a comparison
look on a phone. The table's phone layout follows the boards that exist, and the result needs a look in
the gallery.

## Open

- **Routing** is not decided. The components only need links with `href`. Asking before a page with
  unsaved changes is left does depend on it.
- RFC 0009 should be brought in line with the table above.
