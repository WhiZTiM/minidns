import { useMediaQuery } from '@chakra-ui/react/hooks'

// useIsPhone is for parts that need other elements on a phone. Sizes alone change in the styles.
export function useIsPhone(): boolean {
  const [isPhone] = useMediaQuery(['(max-width: 767.98px)'], { ssr: false })
  return isPhone
}
