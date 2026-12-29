import { Box } from '@chakra-ui/react/box'

// Swatch is the small square of a legend.
export function Swatch({ color }: { color: string }) {
  return <Box as="span" boxSize="10px" flex="none" borderRadius="2px" bg={color} aria-hidden />
}
