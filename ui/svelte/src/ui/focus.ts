// focusPageTitle keeps the place of a person who uses the keyboard, when what had the focus is gone.
export function focusPageTitle() {
  document.querySelector<HTMLElement>('h1[tabindex="-1"]')?.focus({ preventScroll: true })
}
