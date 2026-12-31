import type { ClientOutcome, DraftCheck } from '../../api/zones'
import type { DraftAnswer } from './draft'

export interface Outcome {
  // The answer that the client gets.
  id: number
  address: string
  groups: string[]
}

// What the server says about a draft. It counts the answers, and here they have ids, because they may have been
// moved in the meantime.
export interface Check {
  client: Outcome
  examples: Outcome[]
  neverUsed: { id: number; coveredBy: number; address: string }[]
  ipv4Only: { id: number; group: string }[]
  onlySource?: string
}

export function readCheck({ client, examples, warnings }: DraftCheck, answers: DraftAnswer[]): Check {
  const readOutcome = ({ answer, address, groups }: ClientOutcome) => ({ id: answers[answer].id, address, groups })
  return {
    client: readOutcome(client),
    examples: examples.map(readOutcome),
    neverUsed: warnings.flatMap((warning) =>
      warning.kind === 'never_used'
        ? [{ id: answers[warning.answer].id, coveredBy: answers[warning.coveredBy].id, address: warning.address }]
        : [],
    ),
    ipv4Only: warnings.flatMap((warning) =>
      warning.kind === 'ipv4_only' ? [{ id: answers[warning.answer].id, group: warning.group }] : [],
    ),
    onlySource: warnings.find((warning) => warning.kind === 'one_source')?.address,
  }
}
