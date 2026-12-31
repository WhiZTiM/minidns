// Copies the text of an element and says whether it could. Without HTTPS a browser has no clipboard, and minidns is
// often opened without it. The text is then selected, so that a person can copy it.
export async function copyFrom(element: HTMLElement): Promise<boolean> {
  try {
    await navigator.clipboard.writeText(element.textContent)
    return true
  } catch {
    getSelection()?.selectAllChildren(element)
    return false
  }
}
