# Svelte and Chakra UI compared on the dashboard

- Date: 2026-12-29
- Related: [RFC 0009](../rfc/0009-ui-design.md),
  [RFC 0002](../rfc/0002-product-requirements.md),
  [mockups](../agent-plans/0009/index.html)

## Question

RFC 0009 leaves the UI framework open. How do Svelte 5 with Bits UI, and React 19 with Chakra UI v3,
compare when both build the same dashboard? Is Ark UI, the direct counterpart of Bits UI, a better
base for either?

The names stand for different layers:

| Layer | Svelte build | Chakra build |
| --- | --- | --- |
| Framework | Svelte | React |
| Behaviour without styling: focus, keyboard, roles | Bits UI | Ark UI, built on Zag |
| Styling | Plain CSS | Emotion |
| Finished look | None, our own design | Chakra UI |

Ark UI can also be used alone, with plain CSS, in Svelte or in React.

## Conclusions

- Both can build the design, and one page of either is well inside the 500 KB budget. Size alone does
  not rule out either.
- Svelte's output is about 2.5 times smaller after compression: 63 KB against 149 KB with brotli in
  round 1, which used more components, and 47 KB against 115 KB in round 2. It paints about three
  times sooner on a slowed CPU, and installs a third as many packages.
- Chakra needs a looser content security policy, or one added hash, because it creates its styles in
  the browser. This is a cost and not a reason to rule it out: injected scripts stay blocked either
  way. Svelte needs no exception.
- Chakra plans to replace its styling engine in v4. There is no beta and no date, but choosing v3 now
  probably means a migration later.
- Neither clearly needs less code. Chakra has the larger set of finished components, and Bits UI the
  smaller community.
- Ark UI does what Bits UI does in a small test, in Svelte and in React, under the strict policy. In
  Svelte it is somewhat larger. It is the first fallback if Bits UI fails or stalls, because the rest
  of the UI stays. React with an unstyled library and plain CSS comes next, ahead of Chakra.

Recommendation (a judgement, not a decision): Svelte with Bits UI and plain CSS. The evidence is one
page, so build the client picker and the record editor before the ADR is accepted. See
[What follows for minidns](#what-follows-for-minidns).

## Method

The dashboard was built twice from the same mock data, by coding agents working from the same brief:

- `ui/svelte`: Svelte 5.63.1, Bits UI 2.24.4, plain CSS
- `ui/chakra`: React 19.3.1, Chakra UI 3.38.0, Emotion 11.14.0

Both use Vite 8.4.6 and TypeScript, and draw their own icons and chart. Round 1 followed an older
design and included a client combobox and a menu. Round 2 is a redesign with an exact specification
and has neither.

All four builds were rebuilt from copies with `npm ci`, and served by one small server that sent the
policy under test. Each was loaded five times in headless Chrome 159 on an Apple M4 Pro, with the CPU
slowed six times. The machine was busy, so small differences in time mean nothing.

The two round 2 pages look the same: at 1280 by 1279, about 500 of 1.6 million pixels differ visibly.

What limits the comparison:

- It is one page with mock data. There are no forms, routes, requests or long live tables.
- Agents wrote it, so it says little about how fast a person would learn or work with either.
- In round 2 the Chakra build consulted the Svelte source to settle open points, so the two are not
  independent.
- An exact custom design favours plain CSS. Chakra's ready-made look, its main advantage, was removed
  to match it. With a design closer to Chakra's defaults the result could differ.

## Measured

KB means 10^3 bytes. Compressed sizes are the sum of all output files, compressed one by one.

| | Svelte, round 1 | Chakra, round 1 | Svelte, round 2 | Chakra, round 2 |
| --- | --- | --- | --- | --- |
| Output, raw | 237 KB | 589 KB | 158 KB | 426 KB |
| Output, gzip | 73 KB | 177 KB | 53 KB | 134 KB |
| Output, brotli | 63 KB | 149 KB | 47 KB | 115 KB |
| First paint, median | 144 ms | 536 ms | 116 ms | 348 ms |
| First paint, range | 100 to 168 ms | 376 to 584 ms | 84 to 124 ms | 184 to 376 ms |
| JS heap | 2.3 MB | 6.3 MB | 1.7 MB | 4.3 MB |
| DOM elements | 444 | 538 | 410 | 420 |
| Source files | 23 | 27 | 28 | 30 |
| Source lines | 1,711 | 1,568 | 2,469 | 2,013 |
| Source lines, not blank | 1,505 | 1,481 | 2,149 | 1,889 |
| Packages installed | 58 | 177 | 58 | 177 |
| Packages shipped to the browser | 11 | 74 | 8 | 33 |
| Type check and build | Pass | Pass, with a chunk size warning | Pass | Pass |

- First paint for Chakra is with the relaxed policy, so that the page is styled. A separate run on the
  same machine gave 100 ms and 324 ms for round 2.
- Source is everything in `src/` except the mock data.
- Installed packages, on macOS arm64, are what a maintainer has to update. The lock files list 84 and
  223, which includes optional packages for other platforms.
- Shipped packages are those with code in the JavaScript file, from its source map.
- Both shrank in round 2 mostly because fewer components are used. Before compression, Bits UI went
  from 90 to 27 KB, and Zag, the logic under Chakra's components, from 142 to 61 KB. Chakra's own
  part went from 131 to 70 KB, partly because its default theme was removed.

### The criteria in RFC 0009

| Criterion or limit | Svelte | Chakra |
| --- | --- | --- |
| Whole UI under 500 KB compressed | On course: 47 to 63 KB for one page | On course: 115 to 149 KB for one page |
| Strict content security policy | Works unchanged | Unstyled under the tested policy. Works in Chrome with one added hash, or with inline styles allowed |
| No requests to other hosts | Pass | Pass |
| Few dependencies and little tooling | 58 packages | 177 packages |
| Accessible dialog | Pass, as far as tested | Pass, as far as tested |
| Accessible menu and combobox | Pass in round 1, as far as tested | Pass in round 1, as far as tested |
| Interactions testable without a cluster | Yes, with mock data | Yes, with mock data |

The budget covers the whole UI, so neither has met it yet. The framework itself is paid for once, but
its components are paid for as they are used. Round 1 is the nearer guide for pages with forms.

### Content security policy

RFC 0009 asks for "the ability to run with a strict content security policy" and names no policy. The
Go server sends none yet. This one was chosen for the comparison:

```text
default-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'
```

| Policy | Svelte | Chakra |
| --- | --- | --- |
| Strict | No errors | Inline styles blocked, page unstyled |
| Strict, with `style-src 'self' 'unsafe-inline'` | Not needed | No errors |
| Strict, with `style-src 'self'` and the hash of an empty string | Not needed | No errors |

- **What matters most is blocking injected scripts, and both builds pass.** An inline script, an event
  handler in HTML and a script from a `data:` address did not run in either, nor in Chakra with
  `'unsafe-inline'` for styles. All three ran without a policy.
- Allowing inline styles is a smaller concession. The strict policies that
  [Google](https://web.dev/articles/strict-csp) and [OWASP][owasp] recommend do not restrict styles.
  It does let injected HTML change how the page looks.
- Svelte's build writes a CSS file. Chakra's styles are created in the browser by Emotion, which adds
  `<style>` elements to the page, and the policy blocks those.
- In a production build Emotion adds the element empty and then inserts rules through the DOM. The
  policy checks only the empty text, so this one hash is enough and does not change between builds:
  `'sha256-47DEQpj8HBSa+/TImW+5JCeuQeRkm5NMpJWZG3hSuFU='`.
- With the hash, screenshots of both rounds in the light theme were identical to those with
  `'unsafe-inline'`. The combobox, menu and drawer of round 1 and the drawer of round 2 worked without
  errors.
- The hash allows only an empty inline style element, so it gives away far less than
  `'unsafe-inline'`. It depends on how Emotion works inside. Going by its source, a development build
  puts text in the elements, so the hash would not work there.
- Emotion also accepts a nonce, but that must be [new for every response][mdn], so the server could
  not serve a fixed `index.html`.

### Ark UI and Bits UI

These are minimal pages, **not comparable with the dashboard builds**. Each has a dialog, a menu and a
client combobox, with the same plain CSS.

| | Raw | Gzip | Brotli | Packages installed |
| --- | --- | --- | --- | --- |
| Svelte and Bits UI 2.24.4 | 207 KB | 63 KB | 54 KB | 56 |
| Svelte and Ark UI 5.25.4 | 237 KB | 74 KB | 64 KB | 130, of which 76 are Zag |
| React and Ark UI 5.40.3 | 399 KB | 121 KB | 103 KB | 113, of which 77 are Zag |
| Svelte alone, one heading | 27 KB | 11 KB | 10 KB | |
| React alone, one heading | 220 KB | 68 KB | 59 KB | |

All three passed the same checks in Chrome under the strict policy, without a violation:

- the menu by keyboard, with focus returning to its button
- choosing several clients, with named groups in the list
- typing `192.0.2.128/26` and choosing it. The page itself offers the typed text as an option
- the dialog: named, focus moves in, Tab stays inside, Escape closes it and focus returns

Ark UI's packages for Svelte and React contain the same 62 folders of components and helpers. They
include a drawer, which Bits UI does not have. The builds here style a dialog as one. The combobox
documents [multiple selection, groups and custom values][ark-combobox].

### Working with each

From the code:

- **Svelte.** Markup, logic and CSS sit in one file per component. The CSS is ordinary, and
  is about half of the 2,469 lines in round 2. Scoped styles do not reach elements that Bits UI
  renders, so those need `:global` and a class name that is unique by hand. Round 2 uses Bits UI only
  for its two dialogs. In round 1 the combobox needed a workaround to combine chips with its input.
- **Chakra.** Styles are typed properties, and responsive values are short to write. Round 2 replaced
  the default theme with four recipes of its own and a set of tokens. The button recipe has to repeat
  its pressed style inside its hover style, because Chakra writes hover later.

Reported by the agent that built the Chakra version, and not checked:

- Names of custom variants are typed only after running Chakra's own command-line tool.
- `width` and `height` properties on SVG elements become CSS.
- The clipboard component replaced the accessible name of a button, which had to be set again.

### Accessibility and keyboard

Checked in round 2 with real key events in headless Chrome. Both behaved the same:

- The first "Why?" button is reached after 22 presses of Tab, with a visible 2 px focus ring.
- Enter opens the drawer and moves focus into it, and Tab stays inside.
- Escape closes the drawer, and focus returns to the button.
- The chart can take focus.

In round 1, under the strict policy for Svelte and with the hash for Chakra, both also passed these
with the keyboard: filtering and choosing several clients in the combobox, choosing from the menu,
reading chart values with the arrow keys, and opening and closing the phone menu. Removing a chip was
done with the pointer. No automated accessibility audit was run.

## Maintenance status

Read from the npm registry and GitHub on 2026-12-29. All are MIT and none is archived. "Releases" are
stable versions in the last 12 months. "Largest share" is the part of the commits in that time made
by the most active account, without bots.

| Library | Current major since | Latest release | Releases | Largest share |
| --- | --- | --- | --- | --- |
| [Svelte](https://github.com/sveltejs/svelte) | 5, 2024-10-19 | 5.63.1, 2026-12-29 | 79 | 249 of 867 |
| [Bits UI](https://github.com/huntabyte/bits-ui) | 2, 2025-05 | 2.24.4, 2026-12-28 | 43 | 100 of 234 |
| [React](https://github.com/facebook/react) | 19, 2024-12-05 | 19.3.1, 2026-10-14 | 20 | 107 of 632 |
| [Chakra UI](https://github.com/chakra-ui/chakra-ui) | 3, 2024-10-22 | 3.38.0, 2026-11-03 | 10 | 139 of 309 |
| [Ark UI](https://github.com/chakra-ui/ark) for React, used by Chakra | 5, 2025-03-06 | 5.40.3, 2026-12-10 | 23 | 216 of 328 |
| Ark UI for Svelte, same repository | 5, 2025-06-23 | 5.25.4, 2026-12-10 | 22 | As above |
| [Zag](https://github.com/chakra-ui/zag), used by Ark UI | 1, 2025-02-22 | 1.50.0, 2026-12-28 | 37 | 656 of 889 |
| [Emotion](https://github.com/emotion-js/emotion), used by Chakra | 11, 2020-11-12 | 11.14.0, 2024-12-09 | 0 | No commits |

- **Ark UI for Svelte** keeps up with the React package: 20 of its 21 release days in the last 12
  months were also React release days, and both use the same version of Zag. Small gaps occur: 5.25.4
  added a combobox property that React already had.
- **People:** Bits UI and Zag each have one npm maintainer, and Ark UI has three.
- **Use:** in the 30 days to 2026-12-28 npm counted 8.3 million downloads of Bits UI, 0.2 million of
  Ark UI for Svelte and 6.5 million of Ark UI for React. On GitHub, Bits UI has about 3,700 stars and
  Chakra about 40,800.
- **Emotion** is quiet. `@emotion/react` has had no release for two years, and the last commit on the
  main branch is from 2025-11-04.
- **Chakra v4** is [planned][chakra-v4] to drop Emotion from the core and build its CSS in advance,
  with Emotion as an optional package that is not built yet. It needs Panda at build time, and plans a
  Vite plugin and a lint rule for styles that cannot be built in advance. On 2026-12-29 there was no
  beta and no date. On 2026-10-01 a contributor to it had guessed late 2026 or early 2027.
- **Security:** `npm audit` reported nothing for either on 2026-12-29. In the last 12 months
  [Svelte](https://github.com/sveltejs/svelte/security/advisories) published 14 advisories and
  [React](https://github.com/facebook/react/security/advisories) six, one of them critical. Going by
  their titles, most of Svelte's and all of React's concern rendering or functions on a server, which
  minidns would not use. At least one of Svelte's concerns the browser.
  [Vite](https://github.com/vitejs/vite/security/advisories), used by both, published 11, nearly all
  about its development server. One is critical, for a server reachable from the network, and is
  [fixed in 8.3.7](https://osv.dev/vulnerability/GHSA-p4f5-76q4-ffq7).
- **Licences:** neither build keeps licence comments in its output, so either needs a file of notices.

[mdn]: https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Content-Security-Policy/style-src
[owasp]: https://cheatsheetseries.owasp.org/cheatsheets/Content_Security_Policy_Cheat_Sheet.html
[ark-combobox]: https://ark-ui.com/docs/components/combobox
[chakra-v4]: https://github.com/chakra-ui/chakra-ui/discussions/10959

## Inferred

- Chakra v4 should remove the policy problem, because its CSS would be a file. The plan does not say
  this. It may save little size: Emotion is 20 of 425 KB before compression. Moving from v3 will take
  work: the plan includes a codemod.
- The difference in size matters little on a home network. The time to run the scripts on an old phone
  is more likely to be noticed.
- The files add 0.16 or 0.43 MB to the binary if embedded uncompressed. Either is small next to the
  20 MB target in RFC 0002. The framework makes no difference to how DNS queries are answered.
- Bits UI is the weakest part of the Svelte option. It is young, and depends heavily on one account.
  Ark UI does not remove that risk but moves it to Zag, which Chakra shares.

## What follows for minidns

**The case for Svelte.** It needs no exception in the policy, ships less code and has far
fewer dependencies. Bits UI is used in few places, and the design is in plain CSS, so replacing Bits
UI would leave most of the UI as it is.

**The case for Chakra.** It brings more finished components, which helps with the many forms still to
come. React has the larger community. The policy problem has a small remedy, and the budget is not in
danger. The amount of code decides nothing: without blank lines, Svelte has 2% more in round 1 and 14%
more in round 2, where about half of its lines are CSS.

**Options not built as pages:**

- **Svelte with Ark UI** keeps everything but the behaviour layer. It costs about 10 KB with brotli in
  the small test and 74 more packages, and far fewer people use it than Bits UI.
- **React with Ark UI, [Base UI](https://www.npmjs.com/package/@base-ui/react) or
  [React Aria Components](https://www.npmjs.com/package/react-aria-components)**, and plain CSS, keeps
  React's community without Emotion. React alone is larger than the small test page in Svelte with
  Bits UI. Base UI and React Aria Components were not measured.

**Recommendation:** Svelte with Bits UI, unchanged by the look at Ark UI. It fits the goals of a small
footprint and few dependencies, and it avoids starting on a styling engine that its own project plans
to replace. Keep Bits UI behind a few components of our own, so that it can be exchanged.

**Try first:** the client picker of RFC 0009 in Svelte with Bits UI, with groups, addresses and typed
CIDRs, using the keyboard alone and a screen reader. If it falls short, build the same picker with Ark
UI in Svelte before considering React.

What would change it, in favour of React with an unstyled library:

- Neither Bits UI nor Ark UI gives a good client picker in Svelte.
- The record editor turns out to be clearly harder in Svelte.
- Contributors turn out to know React and not Svelte.

Chakra would be worth another look only if v4 is stable before work on the UI starts. The choice needs
an ADR, which RFC 0009 asks to weigh no framework too. That was not tested here.

## Not verified

- Safari and Firefox, including whether they accept the hash for Emotion.
- Real phones, and any slow device. The CPU was slowed in Chrome only.
- Screen readers, including with Ark UI.
- Text at 200%, and contrast as rendered.
- Size and speed with all the pages, routing and live data.
- Serving either UI from the Go server.
