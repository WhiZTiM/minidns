import { Box } from '@chakra-ui/react/box'
import { Flex } from '@chakra-ui/react/flex'
import { Grid } from '@chakra-ui/react/grid'
import { useState } from 'react'
import { getDashboard, type ClusterNode, type NodeName, type Range } from '../mock'
import { getNodes, type MockState } from '../mockRedesign'
import { useIsPhone } from '../useIsPhone'
import type { PauseControl } from '../usePause'
import { Activity } from './Activity'
import { Attention } from './Attention'
import { BlockedNames } from './BlockedNames'
import { BusiestClients } from './BusiestClients'
import { DevicePanel } from './DevicePanel'
import { NodeList } from './NodeList'
import { Verdict } from './Verdict'
import { WhyDrawer } from './WhyDrawer'

export function Dashboard({ state, pauseControl }: { state: MockState; pauseControl: PauseControl }) {
  const isPhone = useIsPhone()
  const [node, setNode] = useState<NodeName>('all')
  const [range, setRange] = useState<Range>('24h')
  const [askedName, setAskedName] = useState<string | null>(null)
  const [allowedNames, setAllowedNames] = useState<string[]>([])

  const isFresh = state === 'fresh'
  const dashboard = getDashboard(node, range)
  const nodes = isFresh ? [] : getNodesIn(range, state)

  const verdict = <Verdict state={state} nodes={nodes} pause={pauseControl.pause} />
  const nodeList = !isFresh && <NodeList nodes={nodes} range={range} />
  const attention = state === 'degraded' && <Attention />
  const panel = !isFresh && <DevicePanel state={state} pauseControl={pauseControl} onAskWhy={setAskedName} />

  function setAllowed(name: string, isAllowed: boolean) {
    const others = allowedNames.filter((allowed) => allowed !== name)
    setAllowedNames(isAllowed ? [...others, name] : others)
  }

  return (
    <Flex
      as="main"
      direction="column"
      gap={{ base: '32px', md: '48px' }}
      maxWidth="1264px"
      padding={{ base: '24px 16px 32px', md: '32px 32px 64px' }}
    >
      {isPhone ? (
        <Flex direction="column" gap="24px">
          {verdict}
          {panel}
          {nodeList}
          {attention}
        </Flex>
      ) : (
        <Flex direction={{ base: 'column', lg: 'row' }} align={{ lg: 'flex-start' }} gap={{ base: '32px', lg: '48px' }}>
          <Flex direction="column" flex="1" minWidth="0" gap={{ base: '32px', lg: '24px' }}>
            {verdict}
            {nodeList}
            {attention}
          </Flex>
          {panel && <Box flex={{ lg: '0 0 320px' }}>{panel}</Box>}
        </Flex>
      )}
      <Activity
        isFresh={isFresh}
        dashboard={dashboard}
        nodes={nodes}
        node={node}
        onNodeChange={setNode}
        range={range}
        onRangeChange={setRange}
      />
      {!isFresh && (
        <Grid
          templateColumns={{ base: 'minmax(0, 1fr)', lg: 'repeat(2, minmax(0, 1fr))' }}
          gap={{ base: '32px', md: '40px', lg: '48px' }}
        >
          <BlockedNames names={dashboard.topBlocked} onAskWhy={setAskedName} />
          <BusiestClients clients={dashboard.topClients} />
        </Grid>
      )}
      <WhyDrawer
        blocked={dashboard.topBlocked.find((blocked) => blocked.name === askedName)}
        range={range}
        isAllowed={askedName !== null && allowedNames.includes(askedName)}
        onAllowedChange={(isAllowed) => askedName !== null && setAllowed(askedName, isAllowed)}
        onClose={() => setAskedName(null)}
      />
    </Flex>
  )
}

// The mock has the counts of each node for 24 hours only. For 7 days they grow like the total does.
function getNodesIn(range: Range, state: MockState): ClusterNode[] {
  const factor = getDashboard('all', range).queries / getDashboard('all', '24h').queries
  return getNodes(state).map((node) => ({
    ...node,
    queries: node.queries === null ? null : Math.round(node.queries * factor),
  }))
}
