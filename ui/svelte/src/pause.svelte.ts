interface Pause {
  until: number | null // Null if the pause lasts until someone resumes blocking.
}

export const blocking = $state<{ pause: Pause | null; now: number }>({ pause: null, now: Date.now() })

export function pauseBlocking(minutes: number | null) {
  blocking.now = Date.now()
  blocking.pause = { until: minutes === null ? null : blocking.now + minutes * 60_000 }
}

export function extendPause(minutes: number) {
  if (blocking.pause?.until) blocking.pause.until += minutes * 60_000
}

export function resumeBlocking() {
  blocking.pause = null
}

// runPauseClock ends a pause when its time is over. Call it while a component is set up.
export function runPauseClock() {
  $effect(() => {
    const until = blocking.pause?.until
    if (!until) return
    const timer = setInterval(() => {
      blocking.now = Date.now()
      if (blocking.now >= until) resumeBlocking()
    }, 1000)
    return () => clearInterval(timer)
  })
}
