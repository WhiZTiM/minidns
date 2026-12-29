import { chakra } from '@chakra-ui/react/styled-system'
import type { HTMLChakraProps } from '@chakra-ui/react/styled-system'
import { SearchIcon } from '../icons'

interface SearchFieldProps extends HTMLChakraProps<'label'> {
  placeholder: string
}

export function SearchField({ placeholder, ...props }: SearchFieldProps) {
  return (
    <chakra.label
      display="flex"
      alignItems="center"
      gap="8px"
      height={{ base: '44px', md: '36px' }}
      px={{ base: '12px', md: '10px' }}
      border="1px solid"
      borderColor="ctl"
      borderRadius="6px"
      color="ink3"
      cursor="text"
      _focusWithin={{ outline: '2px solid', outlineColor: 'focus', outlineOffset: '2px' }}
      {...props}
    >
      <SearchIcon />
      <chakra.input
        type="search"
        aria-label="Search"
        placeholder={placeholder}
        flex="1"
        minWidth="0"
        padding="1px 2px"
        bg="transparent"
        color="ink"
        fontSize={{ base: '16px', md: '14px' }}
        outline="none"
      />
    </chakra.label>
  )
}
