const shortest = 12

export const passwordHint = `At least ${shortest} characters.`

// checkPassword returns why a new password is refused, or nothing.
export function checkPassword(password: string) {
  return password.length < shortest ? `Use at least ${shortest} characters.` : undefined
}
