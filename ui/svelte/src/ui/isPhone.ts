import { MediaQuery } from 'svelte/reactivity'

// The same limit as in the style sheets. Below it a page has other content, not only another layout.
export const isPhone = new MediaQuery('(width < 768px)')
