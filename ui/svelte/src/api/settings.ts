import { answerRead, ApiError, confirmWrite, exampleState } from './api'

export type SettingGroup = 'Blocking' | 'Speed and memory' | 'Query log' | 'Cluster'

export interface Setting {
  key: string
  // The common ones have a place on the page. The others are only in the list of keys.
  common?: { group: SettingGroup; title: string }
  description: string
  // Left out, the value is a size or a time, such as "64MB" and "2s".
  options?: { value: string; text: string }[]
  example?: string
  // The value for all nodes. Left out if nobody has set one.
  value?: string
  builtIn: string
  // What the built in value means: "up to 48MB".
  builtInNote?: string
  // Nodes with a value of their own. Left out if a node cannot have one.
  nodeValues?: Record<string, string>
  needsRestart?: boolean
  // It stands in config.yaml.
  isReadOnly?: boolean
}

const yesOrNo = [
  { value: 'true', text: 'Yes' },
  { value: 'false', text: 'No' },
]

let settings: Setting[] = [
  {
    key: 'cluster.heartbeat.interval',
    common: { group: 'Cluster', title: 'Time between heartbeats' },
    description:
      'How often the nodes tell each other that they are there. A shorter time finds a node that stopped sooner.',
    example: 'A time such as 2s or 500ms.',
    builtIn: '2s',
  },
  {
    key: 'cluster.listen',
    description: 'Where minidns listens for the other nodes.',
    builtIn: ':6813',
    isReadOnly: true,
  },
  {
    key: 'dns.block.response',
    common: { group: 'Blocking', title: 'Answer for a blocked name' },
    description: 'What a device gets when it asks for a name that is blocked.',
    options: [
      { value: 'nxdomain', text: 'The name does not exist' },
      { value: 'zero', text: 'The addresses 0.0.0.0 and ::' },
    ],
    builtIn: 'nxdomain',
  },
  {
    key: 'dns.blocklist.storage',
    common: { group: 'Blocking', title: 'Where blocklists are kept' },
    description: 'In memory they are read faster. On the disk they leave more memory free.',
    options: [
      { value: 'auto', text: 'Automatic' },
      { value: 'memory', text: 'In memory' },
      { value: 'disk', text: 'On the disk' },
    ],
    builtIn: 'auto',
    nodeValues: {},
  },
  {
    key: 'dns.cache.size',
    common: { group: 'Speed and memory', title: 'Memory for remembered answers' },
    description:
      'How much memory minidns may use to remember answers, so that it does not have to ask upstream again.',
    example: 'A size such as 96MB, or auto.',
    value: '64MB',
    builtIn: 'auto',
    builtInNote: 'up to 48MB, and less when memory is short',
    nodeValues: { 'pi-2': '16MB' },
    needsRestart: true,
  },
  {
    key: 'dns.listen',
    description: 'Where minidns listens for DNS queries.',
    builtIn: ':53',
    isReadOnly: true,
  },
  {
    key: 'dns.upstream.default',
    description: 'The group of resolvers that is asked when no routing rule fits. It is chosen under Upstreams.',
    builtIn: 'default',
  },
  {
    key: 'querylog.disk.enabled',
    common: { group: 'Query log', title: 'Keep the query log on disk' },
    description: 'On the disk it is still there after a restart. In memory only the newest queries are kept.',
    options: yesOrNo,
    value: 'true',
    builtIn: 'false',
    nodeValues: {},
  },
  {
    key: 'querylog.viewers',
    common: { group: 'Query log', title: 'Viewers can read the query log' },
    description: 'The query log shows which device asked for which name.',
    options: yesOrNo,
    builtIn: 'false',
  },
  {
    key: 'sys.download.buffer_size',
    description: 'How much of a blocklist is held in memory while it is downloaded.',
    example: 'A size such as 64KB.',
    builtIn: '64KB',
    nodeValues: {},
  },
  {
    key: 'sys.memory.limit',
    common: { group: 'Speed and memory', title: 'Memory limit for minidns' },
    description: 'minidns uses less memory for remembered answers and lists when it comes close to this.',
    example: 'A size such as 256MB.',
    builtIn: '256MB',
    nodeValues: {},
  },
]

if (exampleState === 'quarantined') change('sys.memory.limit', { value: '64MB' })
if (exampleState === 'fresh' || exampleState === 'off') change('dns.cache.size', { value: undefined, nodeValues: {} })

export async function getSettings(): Promise<Setting[]> {
  return answerRead(settings)
}

// saveSetting sets the value for all nodes. Without one, the built in value is used again.
export async function saveSetting(key: string, value?: string) {
  await confirmWrite()
  if (value !== undefined) checkValue(key, value)
  change(key, { value })
}

// saveNodeValue sets the value for one node. Without one, it uses the value for all nodes again.
export async function saveNodeValue(key: string, node: string, value?: string) {
  await confirmWrite()
  if (value !== undefined) checkValue(key, value)
  const { nodeValues } = settings.find((setting) => setting.key === key)!
  const others = Object.entries(nodeValues ?? {}).filter(([name]) => name !== node)
  change(key, { nodeValues: Object.fromEntries(value === undefined ? others : [...others, [node, value]]) })
}

// For the example data of the cluster.
export function resetExampleSetting(key: string) {
  change(key, { value: undefined })
}

function change(key: string, changes: Partial<Setting>) {
  settings = settings.map((setting) => (setting.key === key ? { ...setting, ...changes } : setting))
}

function checkValue(key: string, value: string) {
  const { options, builtIn, example } = settings.find((setting) => setting.key === key)!
  if (options || value === builtIn) return
  const form = /\ds$/.test(builtIn) ? /^\d+(ms|s|m)$/ : /^\d+(KB|MB|GB)$/
  if (!form.test(value)) throw new ApiError('validation_failed', 'Not saved.', { value: `Type ${lowerFirst(example!)}` })
}

function lowerFirst(text: string) {
  return text[0].toLowerCase() + text.slice(1)
}
