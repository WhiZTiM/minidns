import { createContext } from 'svelte'
import type { Cluster } from './api/cluster'
import type { Me } from './api/session'

interface Frame {
  readonly cluster: Cluster
  readonly me: Me
  // Call it after a change that alters the status or the role.
  reload: () => Promise<void>
}

// What Shell has loaded before it shows a page. Call getFrame while a page or a part of it starts.
export const [getFrame, setFrame] = createContext<Frame>()
