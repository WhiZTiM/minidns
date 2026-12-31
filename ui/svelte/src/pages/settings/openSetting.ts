import { leave, setQuery } from '../../routing.svelte'

// The address says which row is open, and whether its value or its nodes are shown, so that other pages link to it.
export function openSetting(view: 'edit' | 'nodes', key: string) {
  leave(() => setQuery({ edit: undefined, nodes: undefined, value: undefined, [view]: key }))
}

export function closeSetting() {
  leave(() => setQuery({ edit: undefined, nodes: undefined, value: undefined }))
}
