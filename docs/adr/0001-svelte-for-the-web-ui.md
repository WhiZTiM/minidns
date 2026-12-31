# 0001: Svelte for the web UI

- Status: Accepted
- Date: 2026-12-31

## Context

[RFC 0009](../rfc/0009-ui-design.md) describes the web UI and leaves the framework to an ADR. The UI has
to stay small, work without a network connection and under a strict content security policy, and be
kept up to date by one maintainer. It has many forms, and some parts that are hard to make accessible
by hand, such as the client picker.

The same dashboard was built in Svelte and in React with Chakra UI. The
[comparison](../agent-research/2026-12-29-004-ui-framework-comparison.md) has the measurements and
their limits.

## Decision

The web UI is written in Svelte 5 with TypeScript, and built with Vite.

- **Styling** is plain CSS, with the colours, sizes and spacing of the design as custom properties.
- **Behaviour that is hard to get right**, such as focus, keyboard and roles in dialogs, menus and
  comboboxes, comes from Bits UI. Pages do not use it directly. They use components of our own, so that
  it can be replaced in one place.

## Alternatives considered

- **React with Chakra UI.** More finished components and a larger community. The same dashboard was
  about 2.5 times larger after compression, took about three times as long to first paint, and
  installed 177 packages instead of 58. It needs an exception in the content security policy, and
  Chakra plans to replace its styling engine in the next major version.
- **Svelte with Ark UI** in place of Bits UI. It did the same in a small test, with 74 more packages.
  It is the first fallback if Bits UI falls short.
- **React with an unstyled library and plain CSS.** Avoids Chakra's styling engine, but React alone is
  larger than a small page in Svelte with Bits UI. It was only tested with a small page.
- **No framework.** Fewest dependencies, but the record editor, the client picker and the live pages
  would need much code of our own. It was not built.

## Consequences

- The browser loads little, and the build needs few packages to be kept up to date.
- The design is our own, so every component has to be built and tested here. Chakra would have brought
  many of them.
- Fewer people know Svelte than React, which may make contributions rarer.
- Bits UI is young and depends heavily on one maintainer. Keeping it behind our own components limits
  the cost of replacing it.
- The evidence is one page with mock data. The client picker and the record editor have not been built
  yet and are the first real test. Safari, Firefox, phones and screen readers have not been tested.
