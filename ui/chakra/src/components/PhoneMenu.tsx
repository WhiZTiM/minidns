import { Drawer } from '@chakra-ui/react/drawer'
import { Portal } from '@chakra-ui/react/portal'
import type { MockState } from '../mockRedesign'
import { SidebarContent } from './Sidebar'

interface PhoneMenuProps {
  state: MockState
  isOpen: boolean
  onClose: () => void
}

// PhoneMenu shows the sidebar over the page. A tap beside it or Escape closes it.
export function PhoneMenu({ state, isOpen, onClose }: PhoneMenuProps) {
  return (
    <Drawer.Root
      open={isOpen}
      onOpenChange={(details) => !details.open && onClose()}
      placement="start"
      aria-label="Menu"
    >
      <Portal>
        <Drawer.Backdrop />
        <Drawer.Positioner>
          <Drawer.Content>
            <SidebarContent state={state} />
          </Drawer.Content>
        </Drawer.Positioner>
      </Portal>
    </Drawer.Root>
  )
}
