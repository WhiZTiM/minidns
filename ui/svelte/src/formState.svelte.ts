import { describeRefusal } from './api/api'
import type { Save } from './ui/types'

// FormState is what a person changes in a form, and how saving it goes. The names of the errors are those of the
// values, and "clients" for a ClientPicker.
export class FormState<Values extends object> {
  values: Values = $state()!
  // Of a ClientPicker.
  hasUnchosenText = $state(false)
  errors = $state.raw<Record<string, string>>({})
  #save = $state.raw<Save>()
  #before: string

  constructor(values: Values) {
    this.values = values
    this.#before = JSON.stringify(values)
  }

  get hasChanges() {
    const isChanged = this.hasUnchosenText || JSON.stringify(this.values) !== this.#before
    return isChanged && this.#save?.kind !== 'saved'
  }

  get save(): Save | undefined {
    return this.#save ?? (this.hasChanges ? { kind: 'changed' } : undefined)
  }

  // The same without "Not saved yet", for a form where nothing was saved before.
  get outcome() {
    return this.#save
  }

  // send returns whether `write` was accepted. If not, the form says why.
  async send(write: (values: Values) => Promise<unknown>) {
    if (this.hasUnchosenText) {
      this.refuse({ clients: 'Choose the client from the list, or remove what you typed.' })
      return false
    }
    this.#save = { kind: 'saving' }
    this.errors = {}
    try {
      await write($state.snapshot(this.values) as Values)
      this.finish()
      return true
    } catch (error) {
      const refusal = describeRefusal(error)
      this.#save = refusal.save
      this.errors = refusal.fields
      return false
    }
  }

  // refuse is for what the form can see by itself.
  refuse(errors: Record<string, string>) {
    this.errors = errors
    this.#save = { kind: 'refused' }
  }

  // finish is for a form whose subject was deleted: it can be left without a question.
  finish() {
    this.#save = { kind: 'saved' }
  }
}
