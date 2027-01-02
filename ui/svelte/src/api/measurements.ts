import { answerRead } from './api'
import { getCluster } from './cluster'

export type Period = '1h' | '24h' | '7d' | '30d'

// One value for each step. Null where there is none: minidns did not run, or the node did not answer.
export type Values = (number | null)[]

export type NodeState = 'Primary' | 'Standby' | 'No answer'

// A node measures itself every few seconds. A step has the average, and for the CPU also the highest value.
export interface NodeMeasurements {
  runningSince: number
  cpu: Values
  cpuHighest: Values
  memoryMB: Values
  freeDiskGB: Values
  writtenMB: Values
  // Left out on a machine that does not tell it, such as most virtual ones.
  temperature?: Values
  // 99 of 100 answers are faster.
  slowAnswerMs: Values
  now: { cpu: number; memoryMB: number; freeDiskGB: number; temperature?: number; slowAnswerMs: number }
}

export interface ClusterEvent {
  at: number
  nodes: string[]
  text: string
}

export interface Measurements {
  period: Period
  stepMinutes: number
  // When each step ended.
  times: number[]
  memoryLimitMB: number
  // Without the nodes that do not answer, because each node keeps its own measurements.
  nodes: Record<string, NodeMeasurements>
  states: Record<string, NodeState[]>
  // Of the configuration, in each step.
  changes: number[]
  // How many changes a standby still had to receive.
  missingChanges: Record<string, number[]>
  usualDelayMs: number
  // How long a message takes there and back.
  links: { from: string; to: string; ms: Values }[]
  // The newest first.
  events: ClusterEvent[]
}

const steps: Record<Period, { count: number; minutes: number }> = {
  '1h': { count: 60, minutes: 1 },
  '24h': { count: 144, minutes: 10 },
  '7d': { count: 168, minutes: 60 },
  '30d': { count: 120, minutes: 360 },
}

const minute = 60_000
const day = 1440

// In minutes before now.
const restart = 670
const listUpdate = 290
const outage = { from: 1180, to: 1130 }
const newestChanges = [2, 31, 95, 160, 240, 262, 405, 1142, 1150, 1163, 1171]
const olderChanges = Array.from({ length: 150 }, (_, index) => 1500 + index * 275 + Math.floor(vary(index) * 240))

const machines: Record<string, { memoryMB: number; freeDiskGB: number; temperature?: number }> = {
  'pi-1': { memoryMB: 111, freeDiskGB: 21.4, temperature: 43 },
  'pi-2': { memoryMB: 97, freeDiskGB: 24.9, temperature: 41 },
}
const otherMachine = { memoryMB: 92, freeDiskGB: 18.2 }

export async function getMeasurements(period: Period): Promise<Measurements> {
  const cluster = await getCluster()
  const { count, minutes: stepMinutes } = steps[period]
  const now = Math.floor(Date.now() / minute) * minute
  // How long ago each step ended.
  const ages = Array.from({ length: count }, (_, index) => (count - 1 - index) * stepMinutes)
  const names = cluster.nodes.map(({ name }) => name)
  const standbys = names.filter((name) => name !== cluster.primary)
  const silent = new Map(cluster.nodes.flatMap((node) => (node.silentMinutes ? [[node.name, node.silentMinutes]] : [])))
  const isNew = names.length === 1
  const hasRestart = names.includes('pi-1') && names.includes('pi-2') && cluster.primary === 'pi-1'
  const hasOutage = names.includes('nas-1')
  const changeAges = isNew ? [2] : [...newestChanges, ...olderChanges]

  function isInStep(age: number, from: number, to = from) {
    return from >= age && to < age + stepMinutes
  }

  function isSilent(name: string, age: number) {
    return age < (silent.get(name) ?? 0) || (name === 'nas-1' && hasOutage && isInStep(age, outage.from, outage.to + 1))
  }

  function getState(name: string, age: number): NodeState {
    if (isSilent(name, age)) return 'No answer'
    // In a longer step it is too short to be seen.
    const isRestarting = hasRestart && stepMinutes <= 10 && isInStep(age, restart)
    if (isRestarting && name === 'pi-1') return 'No answer'
    return name === cluster.primary || (isRestarting && name === 'pi-2') ? 'Primary' : 'Standby'
  }

  function countMissing(name: string, age: number) {
    if (!isSilent(name, age)) return 0
    const start = age < outage.to ? silent.get(name)! : outage.from
    const end = age < outage.to ? age : Math.max(age, outage.to)
    return changeAges.filter((changeAge) => changeAge < start && changeAge >= end).length
  }

  function measure(name: string): NodeMeasurements {
    const machine = machines[name] ?? otherMachine
    const seed = names.indexOf(name) * 31 + stepMinutes
    const runningFor = isNew ? 12 : name === 'pi-1' ? restart : 23 * day
    const isFull = cluster.fullDisk?.node === name
    const freeDiskGB = isFull ? 0.1 : machine.freeDiskGB

    function build(getValue: (age: number, random: number, isUpdating: boolean) => number): Values {
      return ages.map((age, index) => {
        const isOff = isNew ? age >= runningFor : getState(name, age) === 'No answer' && name === 'pi-1'
        const isUpdating = !isNew && isInStep(age % day, listUpdate)
        return isOff ? null : getValue(age, vary(index + seed), isUpdating)
      })
    }

    const cpu = build((age, random, isUpdating) => {
      return 1 + getLoad(age) * 2.6 + random * 0.9 + (isUpdating ? 18 / Math.sqrt(stepMinutes) : 0)
    })
    const rise = (age: number) => (name === 'pi-1' && age < restart && age > restart - 240 ? (age - restart + 240) / 240 : 0)
    return {
      runningSince: now - runningFor * minute,
      cpu,
      cpuHighest: build((_, random, isUpdating) => 6 + random * 7 + (isUpdating ? 52 : 0)),
      memoryMB: build((age, random, isUpdating) => {
        return machine.memoryMB - 2 + random * 4 - rise(age) * 34 + (isUpdating ? 41 / Math.sqrt(stepMinutes / 10 + 1) : 0)
      }),
      freeDiskGB: build((age) => freeDiskGB + (age / day) * 0.045),
      writtenMB: build((age, random, isUpdating) => {
        return stepMinutes * 0.016 * (0.8 + getLoad(age) * 0.5 + random * 0.3) + (isUpdating ? 65 : 0)
      }),
      temperature:
        machine.temperature === undefined
          ? undefined
          : build((age, random, isUpdating) => {
              return machine.temperature! + getLoad(age) * 3 + random * 1.4 + (isUpdating ? 5 : 0)
            }),
      slowAnswerMs: build((_, random) => 24 + random * 16 + (random > 0.97 ? 55 : 0)),
      now: {
        cpu: 2.9,
        memoryMB: machine.memoryMB,
        freeDiskGB,
        temperature: machine.temperature === undefined ? undefined : machine.temperature + 2,
        slowAnswerMs: 34,
      },
    }
  }

  const events: ClusterEvent[] = [...silent].map(([name, minutes]) => {
    return { at: minutes, nodes: [name], text: `${name} stopped answering` }
  })
  if (!isNew) events.push({ at: listUpdate, nodes: names, text: 'Blocklists updated' })
  if (hasRestart) events.push({ at: restart, nodes: ['pi-1', 'pi-2'], text: 'pi-1 restarted, pi-2 took over' })
  if (hasOutage) {
    events.push({ at: outage.to, nodes: ['nas-1'], text: 'nas-1 is back, and caught up' })
    events.push({ at: outage.from, nodes: ['nas-1'], text: 'nas-1 stopped answering' })
  }

  const pairs = names.flatMap((from, index) => names.slice(index + 1).map((to) => ({ from, to })))
  return answerRead({
    period,
    stepMinutes,
    times: ages.map((age) => now - age * minute),
    memoryLimitMB: 256,
    nodes: Object.fromEntries(names.filter((name) => !silent.has(name)).map((name) => [name, measure(name)])),
    states: Object.fromEntries(names.map((name) => [name, ages.map((age) => getState(name, age))])),
    changes: ages.map((age) => changeAges.filter((changeAge) => isInStep(age, changeAge)).length),
    missingChanges: Object.fromEntries(standbys.map((name) => [name, ages.map((age) => countMissing(name, age))])),
    usualDelayMs: 45,
    links: pairs.map(({ from, to }, pair) => ({
      from,
      to,
      ms: ages.map((age, index) => {
        if (isSilent(from, age) || isSilent(to, age)) return null
        const random = vary(index + pair * 17)
        return (to === 'nas-1' ? 1.3 : 0.6) * (1 + random * 0.5 + (random > 0.975 ? 2 : 0))
      }),
    })),
    events: events.filter(({ at }) => at < count * stepMinutes).map((event) => ({ ...event, at: now - event.at * minute })),
  })

  // From 0 to 1, as busy as people are at that time of the day.
  function getLoad(age: number) {
    const hour = new Date(now - age * minute).getHours()
    if (hour < 6) return 0.12
    if (hour < 9) return 0.45
    if (hour < 17) return 0.7
    return hour < 23 ? 1 : 0.4
  }
}

// The same number for the same seed, from 0 to 1, so that the example does not jump when it is read again.
function vary(seed: number) {
  const value = Math.sin(seed * 127.1 + 11.7) * 43758.5453
  return value - Math.floor(value)
}
