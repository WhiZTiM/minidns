import { chakra, useRecipe } from '@chakra-ui/react/styled-system'
import { ChevronIcon } from '../icons'

interface SelectProps<Value extends string> {
  label: string
  value: Value
  options: { value: Value; text: string }[]
  onChange: (value: Value) => void
  fontWeight?: string
}

// Select looks like a button that is as wide as the chosen text. The real select lies over it,
// invisible, and opens the list of the browser.
export function Select<Value extends string>({ label, value, options, onChange, fontWeight }: SelectProps<Value>) {
  const buttonStyles = useRecipe({ key: 'button' })({ variant: 'outline' })
  return (
    <chakra.div
      css={buttonStyles}
      position="relative"
      flex={{ base: '1', md: 'none' }}
      fontWeight={fontWeight}
      _focusWithin={{ outline: '2px solid', outlineColor: 'focus', outlineOffset: '2px' }}
    >
      <span aria-hidden>{options.find((option) => option.value === value)?.text}</span>
      <ChevronIcon />
      <chakra.select
        aria-label={label}
        value={value}
        onChange={(event) => onChange(event.target.value as Value)}
        position="absolute"
        inset="0"
        width="100%"
        opacity="0"
        cursor="pointer"
      >
        {options.map((option) => (
          <option key={option.value} value={option.value}>
            {option.text}
          </option>
        ))}
      </chakra.select>
    </chakra.div>
  )
}
