import type { Snippet } from 'svelte'
import type { HTMLInputAttributes } from 'svelte/elements'

// Text on the page. A snippet is only needed for a link or a name inside it.
export type Content = string | Snippet

// Something to do or to open. A component draws the button for it. A string for disabled is the reason.
export type Action = { text: string; kind?: 'danger'; disabled?: boolean | string } & (
  | { href: string; onChoose?: never }
  | { onChoose: () => void; href?: never }
)

// How the saving of a form is going. 'behind' is saved, but not on every node yet. The text replaces the usual words.
export interface Save {
  kind: 'changed' | 'saving' | 'saved' | 'behind' | 'refused'
  text?: string
}

// What a page may set on the input of a field. The field sets the others itself.
export type InputAttributes = Omit<
  HTMLInputAttributes,
  'id' | 'type' | 'class' | 'style' | 'value' | 'checked' | 'aria-describedby' | 'aria-invalid' | 'aria-labelledby'
>
