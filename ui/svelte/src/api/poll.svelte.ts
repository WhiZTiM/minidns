// poll repeats a task while the component is there. A hidden tab does not ask.
export function poll(seconds: number, task: () => void) {
  $effect(() => {
    const timer = setInterval(() => {
      if (!document.hidden) task()
    }, seconds * 1000)
    return () => clearInterval(timer)
  })
}
