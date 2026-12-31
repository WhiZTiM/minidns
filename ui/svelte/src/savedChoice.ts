// Small choices that this browser remembers. A browser may refuse to store anything, and the UI works without it.

export function readSavedChoice(name: string): string | null {
  try {
    return localStorage.getItem(name)
  } catch {
    return null
  }
}

export function saveChoice(name: string, choice: string) {
  try {
    localStorage.setItem(name, choice)
  } catch {
    // It holds until the page is loaded again.
  }
}
