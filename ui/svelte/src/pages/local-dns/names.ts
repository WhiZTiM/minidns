// readName gives a typed name its usual form.
export function readName(typed: string): string {
  return typed.trim().toLowerCase().replace(/\.$/, '')
}

export function isDomain(name: string): boolean {
  return name.length <= 253 && name.split('.').every((label) => /^\w([\w-]{0,61}\w)?$/.test(label))
}

const wrongCharacter = 'A name has only letters, digits and hyphens between its dots.'

export function isFullName(name: string): boolean {
  return isDomain(name) && name.includes('.')
}

export function getDomainError(name: string): string | undefined {
  if (!name) return 'Give the name of a domain, such as home.example.com.'
  return isDomain(name) ? undefined : wrongCharacter
}

export function getFullNameError(name: string): string | undefined {
  if (!name.includes('.')) return 'Give the full name, such as nas.home.example.com.'
  return isDomain(name) ? undefined : wrongCharacter
}
