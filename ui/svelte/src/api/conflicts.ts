import { answerRead, confirmWrite, exampleState } from './api'
import { changeExampleCluster } from './cluster'

export interface Side {
  // The node that was the primary on it last.
  node: string
  // DNS uses it until someone chooses.
  isInUse: boolean
}

// Something that was changed on more than one side.
export interface ConflictItem {
  id: string
  // "Local name", with the name, or "Setting: answer for a blocked name".
  title: string
  name?: string
  // For a sentence: "name" or "setting".
  noun: string
  // One value for each side.
  parts: { title: string; values: { text: string; isName?: boolean }[] }[]
  // One for each side. The clocks of the nodes may differ.
  changes: { by: string; time: string }[]
}

// Two changes that do not fit together, which no choice of a side can settle.
export interface Mismatch {
  id: string
  text: string
  clear: { link: { text: string; href: string }; rest: string }
}

export interface MergedItem {
  id: string
  item: string
  name?: string
  whatHappened: string
  // What of the other side was not used.
  setAside?: string
  writtenBy: string[]
}

export interface Merge {
  // How the nodes lost each other.
  nodes: [string, string]
  at: number
  sides: Side[]
  items: ConflictItem[]
  mismatches: Mismatch[]
  merged: MergedItem[]
}

const hasConflicts = exampleState === 'conflicts' || exampleState === 'two-banners'

const nodes: Merge['nodes'] = hasConflicts ? ['pi-1', 'pi-2'] : ['pi-1', 'nas-1']

const merge: Merge = {
  nodes,
  at: Date.now() - (hasConflicts ? 20 * 60_000 : 2 * 24 * 60 * 60_000),
  sides: hasConflicts
    ? [
        { node: 'pi-1', isInUse: true },
        { node: 'pi-2', isInUse: false },
      ]
    : [],
  items: hasConflicts
    ? [
        {
          id: 'nas',
          title: 'Local name',
          name: 'nas.home.example.com',
          noun: 'name',
          parts: [
            {
              title: 'Answer for VPN',
              values: [
                { text: '192.0.2.200', isName: true },
                { text: '192.0.2.200', isName: true },
              ],
            },
            {
              title: 'Answer for everyone else',
              values: [
                { text: '192.0.2.10', isName: true },
                { text: '192.0.2.12', isName: true },
              ],
            },
          ],
          changes: [
            { by: 'ada', time: '13:58' },
            { by: 'sam', time: '14:02' },
          ],
        },
        {
          id: 'blocked',
          title: 'Setting: answer for a blocked name',
          noun: 'setting',
          parts: [
            { title: 'Value', values: [{ text: 'Name does not exist' }, { text: '0.0.0.0, ::', isName: true }] },
          ],
          changes: [
            { by: 'ada', time: '13:51' },
            { by: 'sam', time: '14:05' },
          ],
        },
      ]
    : [],
  mismatches: hasConflicts
    ? [
        {
          id: 'vpn',
          text:
            'The group VPN was deleted on pi-2’s side, and nas.home.example.com uses it on pi-1’s side. ' +
            'The group stays until nothing uses it.',
          clear: {
            link: { text: 'Open client groups', href: '/client-groups' },
            rest: 'and delete the group, or keep it',
          },
        },
      ]
    : [],
  merged: makeExampleMerged(),
}

// getMerge describes the last time that nodes found each other again after both had taken changes. Null if
// they never did.
export async function getMerge(): Promise<Merge | null> {
  if (exampleState === 'fresh' || exampleState === 'off') return answerRead(null)
  return answerRead(merge)
}

// previewSides says why a combination of sides cannot work, such as a name that needs a group of the other side.
export async function previewSides(choices: Record<string, number>): Promise<{ problem?: string }> {
  return answerRead(Object.keys(choices).length > 0 ? {} : { problem: 'Nothing is chosen.' })
}

export function downloadSides() {
  const file = new Blob([JSON.stringify(merge.items, undefined, 2)], { type: 'application/json' })
  const link = document.createElement('a')
  link.href = URL.createObjectURL(file)
  link.download = 'minidns-conflicts.json'
  link.click()
  URL.revokeObjectURL(link.href)
}

// keepSides settles every item. The choice is the place of a side, by the id of the item.
export async function keepSides(choices: Record<string, number>) {
  await confirmWrite()
  if (merge.items.some((item) => choices[item.id] === undefined)) throw new Error('An item has no side.')
  merge.items = []
  merge.sides = []
  changeExampleCluster({ conflicts: undefined })
}

function makeExampleMerged(): MergedItem[] {
  const [one, other] = nodes
  const names = ['tv', 'printer', 'camera', 'desk', 'doorbell', 'games', 'music', 'office', 'pi', 'tablet', 'vacuum']
  return [
    { id: 'ads', item: 'Blocklist Ads', whatHappened: `Turned on, on ${one}’s side only`, writtenBy: ['ada'] },
    {
      id: 'cdn',
      item: 'Allowed name',
      name: 'cdn.example.net',
      whatHappened: `Added on ${other}’s side only`,
      writtenBy: ['sam'],
    },
    {
      id: 'social',
      item: 'Blocklist Social media',
      whatHappened: `Stays off, as set on ${other}’s side`,
      setAside: `a new address for it on ${one}’s side`,
      writtenBy: ['sam', 'ada'],
    },
    ...names.map((name, place) => ({
      id: name,
      item: 'Local name',
      name: `${name}.home.example.com`,
      whatHappened: `Added on ${place % 3 ? one : other}’s side only`,
      writtenBy: [place % 3 ? 'ada' : 'sam'],
    })),
  ]
}
