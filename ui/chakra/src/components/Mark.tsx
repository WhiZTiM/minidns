import { chakra, type HTMLChakraProps } from '@chakra-ui/react/styled-system'

export type MarkKind = 'ok' | 'warn' | 'bad' | 'block'

const square = <path d="M0.5 0.5h9v9h-9z" />
const shapes = {
  ok: <circle cx="5" cy="5" r="5" />,
  warn: <path d="M5 0.4 10 9.6H0Z" />,
  bad: square,
  block: square,
}

interface MarkProps extends HTMLChakraProps<'svg'> {
  kind: MarkKind // Also the name of its colour.
}

// Mark shows a status by its shape and colour. The words belong beside it.
export function Mark({ kind, ...props }: MarkProps) {
  return (
    <chakra.svg viewBox="0 0 10 10" boxSize="10px" flex="none" fill={kind} aria-hidden {...props}>
      {shapes[kind]}
    </chakra.svg>
  )
}
