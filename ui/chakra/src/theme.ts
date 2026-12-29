import { defaultBaseConfig } from '@chakra-ui/react/preset-base'
import { createSystem, defineConfig, defineRecipe, defineSlotRecipe } from '@chakra-ui/react/styled-system'

const lightDark = (light: string, dark: string) => ({ value: { _light: light, _dark: dark } })

const buttonRecipe = defineRecipe({
  className: 'chakra-button',
  base: {
    display: 'inline-flex',
    alignItems: 'center',
    justifyContent: 'center',
    height: { base: '44px', md: '36px' },
    borderRadius: '6px',
    color: 'ink',
    whiteSpace: 'nowrap',
    cursor: 'pointer',
    // Pressing is repeated inside of hovering, which Chakra writes later in the style sheet.
    _hover: { bg: 'hover', _active: { bg: 'line2' } },
    _active: { bg: 'line2' },
  },
  variants: {
    variant: {
      outline: {
        gap: '6px',
        px: '12px',
        border: '1px solid',
        borderColor: 'ctl',
        fontSize: { base: '16px', md: '14px' },
        fontWeight: '500',
      },
      solid: {
        px: '12px',
        border: '1px solid',
        borderColor: 'ink',
        bg: 'ink',
        color: 'bg',
        fontSize: { base: '16px', md: '14px' },
        fontWeight: '600',
        _hover: { bg: 'ink', opacity: '0.86', _active: { bg: 'ink', opacity: '0.72' } },
        _active: { bg: 'ink', opacity: '0.72' },
      },
      ghost: { gap: '8px', px: { base: '8px', md: '10px' } },
    },
  },
})

const linkRecipe = defineRecipe({
  className: 'chakra-link',
  base: { color: 'ink', cursor: 'pointer', textUnderlineOffset: '3px' },
  variants: {
    variant: {
      // A link in text.
      underline: {
        // On a phone the area to tap is 44 px high. The text stays as it is.
        position: { base: 'relative', md: 'static' },
        _after: { hideFrom: 'md', content: '""', position: 'absolute', inset: 'calc(50% - 22px) 0' },
        whiteSpace: 'nowrap',
        textDecoration: 'underline',
        textDecorationThickness: '1px',
        textDecorationColor: 'ctl',
        _hover: { textDecorationThickness: '2px', textDecorationColor: 'ink' },
      },
      // A number or a name that leads to the query log.
      plain: {
        _hover: { textDecoration: 'underline', textDecorationThickness: '1px', textDecorationColor: 'ink' },
      },
    },
  },
})

const tableRecipe = defineSlotRecipe({
  className: 'chakra-table',
  slots: ['root', 'body', 'row', 'columnHeader', 'cell'],
  base: {
    root: { width: '100%', tableLayout: 'fixed', borderCollapse: 'separate', borderSpacing: '0' },
    columnHeader: {
      pb: '6px',
      textStyle: 'tableHead',
      color: 'ink3',
      textAlign: 'start',
      borderBottom: '1px solid',
      borderColor: 'line2',
    },
    body: { '& tr:hover': { bg: 'hover' } },
    cell: { height: '36px', textAlign: 'start', borderBottom: '1px solid', borderColor: 'line' },
  },
})

const drawerRecipe = defineSlotRecipe({
  className: 'chakra-drawer',
  slots: ['backdrop', 'positioner', 'content'],
  base: {
    backdrop: { position: 'fixed', inset: '0', zIndex: '1', bg: 'scrim' },
    positioner: { position: 'fixed', inset: '0', zIndex: '1', display: 'flex' },
    content: { display: 'flex', flexDirection: 'column', height: '100%', overflowY: 'auto', outline: 'none' },
  },
  variants: {
    placement: {
      // The menu on a phone.
      start: {
        content: { width: '208px', bg: 'side', borderRight: '1px solid', borderColor: 'line' },
      },
      // "Why?"
      end: {
        backdrop: { _open: { animation: 'fade-in 160ms ease-out', _motionReduce: { animation: 'none' } } },
        positioner: { justifyContent: 'flex-end' },
        content: {
          width: { base: '100%', md: '480px' },
          bg: 'over',
          borderLeft: { md: '1px solid' },
          borderColor: { md: 'line2' },
          _open: { animation: 'drawer-in 160ms ease-out', _motionReduce: { animation: 'none' } },
        },
      },
    },
  },
})

// Only what the page uses, instead of the default system of Chakra. All lengths are in px, as in the
// design.
const config = defineConfig({
  preflight: true,
  globalCss: {
    '*': { '--global-font-mono': 'fonts.mono', '--global-font-body': 'fonts.body' },
    html: {
      bg: 'bg',
      color: 'ink',
      textStyle: 'body',
      textRendering: 'auto',
      // Keeps the focused element clear of the search bar at the bottom of a phone.
      scrollPaddingBottom: { base: '72px', md: '0' },
    },
    '*::placeholder': { color: 'ink3', opacity: '1' },
    ':focus-visible': { outline: '2px solid', outlineColor: 'focus', outlineOffset: '2px', borderRadius: '4px' },
  },
  theme: {
    breakpoints: { md: '768px', lg: '1120px' },
    keyframes: {
      'fade-in': { from: { opacity: '0' } },
      'drawer-in': { from: { opacity: '0', transform: 'translateX(16px)' } },
    },
    tokens: {
      fonts: {
        body: { value: "system-ui, -apple-system, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif" },
        mono: { value: "ui-monospace, SFMono-Regular, Menlo, Consolas, 'Liberation Mono', monospace" },
      },
    },
    semanticTokens: {
      colors: {
        bg: lightDark('#FBFBF9', '#151716'),
        side: lightDark('#F1F1ED', '#101211'),
        panel: lightDark('#F1F1ED', '#1F2221'),
        over: lightDark('#FFFFFF', '#1F2221'),
        hover: lightDark('#E6E6E0', '#2A2E2C'),
        line: lightDark('#DDDDD7', '#2E3230'),
        line2: lightDark('#C2C2BB', '#454A47'),
        ctl: lightDark('#85857F', '#7A7F7C'),
        ink: lightDark('#1B1D1C', '#ECEEEC'),
        ink2: lightDark('#4F5351', '#B7BBB8'),
        ink3: lightDark('#686C69', '#959A97'),
        ok: lightDark('#1B7F47', '#4FC381'),
        warn: lightDark('#B26200', '#E8A83C'),
        bad: lightDark('#C5321D', '#FF8370'),
        block: lightDark('#3B48C4', '#96A0FF'),
        cache: lightDark('#454A48', '#C2C6C3'),
        up: lightDark('#8B908D', '#6C726F'),
        ans: lightDark('#5F6462', '#7F8582'),
        scrim: lightDark('rgba(27, 29, 28, 0.32)', 'rgba(0, 0, 0, 0.56)'),
        focus: lightDark('#3B48C4', '#96A0FF'),
      },
    },
    textStyles: {
      verdict: {
        value: {
          fontSize: { base: '22px', md: '26px' },
          lineHeight: { base: '28px', md: '32px' },
          fontWeight: '600',
          letterSpacing: '-0.01em',
        },
      },
      figure: {
        value: {
          fontSize: { base: '32px', md: '40px' },
          lineHeight: { base: '36px', md: '44px' },
          fontWeight: '600',
          letterSpacing: '-0.02em',
          fontVariantNumeric: 'tabular-nums',
        },
      },
      sectionHeading: { value: { fontSize: '15px', lineHeight: '20px', fontWeight: '600' } },
      smallHeading: { value: { fontSize: '13px', lineHeight: '18px', fontWeight: '600' } },
      tableHead: { value: { fontSize: '12px', lineHeight: '16px', fontWeight: '600' } },
      sentence: { value: { fontSize: '15px', lineHeight: '22px' } },
      body: { value: { fontSize: '14px', lineHeight: '20px' } },
      small: { value: { fontSize: '13px', lineHeight: '18px' } },
      caption: { value: { fontSize: '12px', lineHeight: '16px' } },
      name: { value: { fontFamily: 'mono', fontSize: '13px', lineHeight: '20px' } },
      wordmark: {
        value: {
          fontFamily: 'mono',
          fontSize: '15px',
          lineHeight: '20px',
          fontWeight: '700',
          letterSpacing: '-0.01em',
        },
      },
    },
    recipes: { button: buttonRecipe, link: linkRecipe },
    slotRecipes: { drawer: drawerRecipe, table: tableRecipe },
  },
})

export const system = createSystem(defaultBaseConfig, config)
