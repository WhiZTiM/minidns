import { chakra } from '@chakra-ui/react/styled-system'
import { Box } from '@chakra-ui/react/box'
import { Button } from '@chakra-ui/react/button'
import { Clipboard } from '@chakra-ui/react/clipboard'
import { Flex } from '@chakra-ui/react/flex'
import { formatClock, formatList, formatMinutes } from '../format'
import { CopyIcon } from '../icons'
import type { ClusterNode } from '../mock'
import { minutesSinceAnswer, servedBy, user, type MockState } from '../mockRedesign'
import type { Pause } from '../usePause'
import { InertLink } from './InertLink'
import { Mark, type MarkKind } from './Mark'

interface VerdictProps {
  state: MockState
  nodes: ClusterNode[]
  pause: Pause | null
}

export function Verdict({ state, nodes, pause }: VerdictProps) {
  const { mark, title, sentence } = state === 'fresh' ? freshVerdict : describe(nodes, pause)

  return (
    <Flex align="flex-start" gap={{ base: '10px', md: '12px' }}>
      <Mark kind={mark} boxSize={{ base: '16px', md: '18px' }} mt={{ base: '6px', md: '7px' }} />
      <Box minWidth="0">
        <chakra.h1 textStyle="verdict" textWrap="balance">
          {title}
        </chakra.h1>
        <chakra.p
          mt="4px"
          maxWidth={state === 'fresh' ? '560px' : undefined}
          textStyle="sentence"
          color="ink2"
          textWrap="pretty"
        >
          {sentence}
        </chakra.p>
        {state === 'fresh' && <SetupAddress />}
      </Box>
    </Flex>
  )
}

interface Description {
  mark: MarkKind
  title: string
  sentence: string
}

const freshVerdict: Description = {
  mark: 'ok',
  title: 'DNS is ready. No queries have arrived yet.',
  sentence:
    'Set this address as the DNS server in your router. This page shows the first query as soon as it arrives.',
}

// describe names the most serious thing that is wrong.
function describe(nodes: ClusterNode[], pause: Pause | null): Description {
  const answering = nodes.filter((node) => node.queries !== null).map((node) => node.name)
  const silent = nodes.filter((node) => node.queries === null).map((node) => node.name)

  if (silent.length > 0) {
    const minutes = minutesSinceAnswer[silent[0] as keyof typeof minutesSinceAnswer]
    return {
      mark: 'warn',
      title: `DNS is answering. ${silent.length === 1 ? 'One node is' : `${silent.length} nodes are`} not.`,
      sentence: `${formatList(answering)} are answering queries. ${formatList(silent)} has not answered for ${formatMinutes(minutes)}.`,
    }
  }
  if (pause) {
    const end =
      pause.until === null || pause.minutesLeft === null
        ? 'someone resumes it'
        : `${formatClock(pause.until)}, ${formatMinutes(pause.minutesLeft)} from now`
    return {
      mark: 'warn',
      title: 'DNS is answering. Blocking is paused.',
      sentence: `Nothing is blocked until ${end}. Paused by ${user.name}.`,
    }
  }
  return {
    mark: 'ok',
    title: 'DNS is working.',
    sentence: `All ${nodes.length} nodes are answering. Nothing needs attention.`,
  }
}

function SetupAddress() {
  return (
    <>
      <Clipboard.Root
        value={servedBy.address}
        translations={{ triggerLabel: (isCopied) => (isCopied ? 'Copied' : 'Copy address') }}
      >
        <Flex mt="16px" wrap="wrap" align="center" gap="12px">
          <chakra.code fontSize={{ base: '18px', md: '20px' }} lineHeight="28px" fontWeight="600">
            {servedBy.address}
          </chakra.code>
          <Clipboard.Trigger asChild>
            <Button variant="outline">
              <CopyIcon />
              <Clipboard.Indicator copied="Copied">Copy address</Clipboard.Indicator>
            </Button>
          </Clipboard.Trigger>
        </Flex>
      </Clipboard.Root>
      <chakra.p mt="16px" textStyle="small">
        <InertLink variant="underline">How to change the DNS server in a router</InertLink>
      </chakra.p>
    </>
  )
}
