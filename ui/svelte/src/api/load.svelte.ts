import { ApiError } from './api'

class Loaded<Data> {
  // Undefined until the first answer. What was loaded stays while it is loaded again.
  data = $state.raw<Data>()
  error = $state.raw<ApiError>()
  #read: () => Promise<Data>
  #newest = 0

  constructor(read: () => Promise<Data>) {
    this.#read = read
    $effect(() => void this.reload())
  }

  reload = async () => {
    this.#newest += 1
    const turn = this.#newest
    try {
      const data = await this.#read()
      if (turn !== this.#newest) return
      this.data = data
      this.error = undefined
    } catch (error) {
      if (!(error instanceof ApiError)) throw error
      if (turn === this.#newest) this.error = error
    }
  }
}

// load reads data for a component, again when something that `read` uses changes. Call it while the component starts.
export function load<Data>(read: () => Promise<Data>) {
  return new Loaded(read)
}
