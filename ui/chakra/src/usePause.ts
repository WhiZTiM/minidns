import { useEffect, useState } from 'react'

const minute = 60_000

export interface Pause {
  until: number | null // Null if blocking stays paused until someone resumes it.
  minutesLeft: number | null
}

export interface PauseControl {
  pause: Pause | null
  start: (minutes: number | null) => void
  addFiveMinutes: () => void
  resume: () => void
}

export function usePause(): PauseControl {
  const [isPaused, setPaused] = useState(false)
  const [until, setUntil] = useState<number | null>(null)
  const [now, setNow] = useState(Date.now)

  useEffect(() => {
    if (!isPaused || until === null) return
    const timer = setInterval(() => {
      setNow(Date.now())
      if (Date.now() >= until) setPaused(false)
    }, 1000)
    return () => clearInterval(timer)
  }, [isPaused, until])

  function start(minutes: number | null) {
    const startedAt = Date.now()
    setNow(startedAt)
    setUntil(minutes === null ? null : startedAt + minutes * minute)
    setPaused(true)
  }

  return {
    pause: isPaused
      ? { until, minutesLeft: until === null ? null : Math.max(1, Math.ceil((until - now) / minute)) }
      : null,
    start,
    addFiveMinutes: () => setUntil((time) => time && time + 5 * minute),
    resume: () => setPaused(false),
  }
}
