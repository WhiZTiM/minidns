import { Link, type LinkProps } from '@chakra-ui/react/link'

// InertLink looks and focuses like a link to a page that this mock does not have.
export function InertLink(props: LinkProps) {
  return <Link href="#" onClick={(event) => event.preventDefault()} {...props} />
}
