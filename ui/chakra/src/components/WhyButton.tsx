import { Link, type LinkProps } from '@chakra-ui/react/link'

interface WhyButtonProps extends Omit<LinkProps, 'onClick'> {
  name: string
  onAsk: (name: string) => void
}

export function WhyButton({ name, onAsk, ...props }: WhyButtonProps) {
  return (
    <Link asChild variant="underline" {...props}>
      <button type="button" aria-label={`Why? ${name}`} aria-haspopup="dialog" onClick={() => onAsk(name)}>
        Why?
      </button>
    </Link>
  )
}
