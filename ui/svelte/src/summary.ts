import { formatMinutes, formatNames, formatTime } from './format'
import { getNodes, minutesSinceAnswer, user, type MockState } from './mockRedesign'
import type { MarkKind } from './ui/Mark.svelte'

export interface Summary {
  mark: MarkKind
  verdict: string
  sentence: string
  status: string
  shortStatus: string // For the top bar of a phone.
}

const healthy = { mark: 'ok', status: 'Healthy', shortStatus: 'Healthy' } as const

export function getNodeNames(state: MockState) {
  const nodes = getNodes(state)
  return {
    answering: nodes.filter((node) => node.queries !== null).map((node) => node.name),
    missing: nodes.filter((node) => node.queries === null).map((node) => node.name),
  }
}

// getSummary says how DNS is doing. The most serious state comes first.
export function getSummary(state: MockState, pause: { until: number | null } | null, now: number): Summary {
  if (state === 'degraded') {
    const { answering, missing } = getNodeNames(state)
    const names = formatNames(missing)
    const minutes = formatMinutes(minutesSinceAnswer['nas-1'])
    return {
      mark: 'warn',
      verdict: 'DNS is answering. One node is not.',
      sentence: `${formatNames(answering)} are answering queries. ${names} has not answered for ${minutes}.`,
      status: `Degraded: ${names} unreachable`,
      shortStatus: 'Degraded',
    }
  }
  if (pause) {
    const end = pause.until
      ? `until ${formatTime(pause.until)}, ${formatMinutes(Math.ceil((pause.until - now) / 60_000))} from now`
      : 'until someone resumes it'
    return {
      mark: 'warn',
      verdict: 'DNS is answering. Blocking is paused.',
      sentence: `Nothing is blocked ${end}. Paused by ${user.name}.`,
      status: 'Blocking paused',
      shortStatus: 'Paused',
    }
  }
  if (state === 'fresh') {
    return {
      ...healthy,
      verdict: 'DNS is ready. No queries have arrived yet.',
      sentence:
        'Set this address as the DNS server in your router. This page shows the first query as soon as it arrives.',
    }
  }
  return {
    ...healthy,
    verdict: 'DNS is working.',
    sentence: `All ${getNodes(state).length} nodes are answering. Nothing needs attention.`,
  }
}
