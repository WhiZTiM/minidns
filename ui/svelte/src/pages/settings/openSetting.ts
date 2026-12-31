import { closeTo, route, withQuery } from '../../routing.svelte'

// The key of the setting whose drawer is open. Other pages link to it with "?edit=", or "?nodes=" as before.
export function getOpenKey() {
  return route.query.get('edit') ?? route.query.get('nodes') ?? undefined
}

export function getSettingHref(key: string) {
  // The open one keeps its whole address, so that its row is found again when the drawer closes.
  if (key === getOpenKey()) return withQuery(route.path)
  return withQuery(route.path, { nodes: undefined, value: undefined, edit: key })
}

export function closeSetting() {
  closeTo(withQuery(route.path, { edit: undefined, nodes: undefined, value: undefined }))
}
