export type Player = { name: string; id: string }
export type Played = {
  id: string
  name: string
  first?: string
  last?: string
  seconds: number
  count: number
  visits: { start: string; end: string }[]
  banned: boolean
  pending: boolean
}
export type Me = { owner: boolean; name: string; can: string[] | null }
export type Helper = { id: string; name: string; can: string[]; servers: string[] }
export type Mod = { id: number; enabled: boolean; passive: boolean; note?: string }
export type Schedule = {
  id: string
  enabled: boolean
  action: string
  days: number[]
  time: string
  everyHours: number
  text: string
  warnMinutes: number
}
export type Boost = { id: string; enabled: boolean; startDay: number; startTime: string; endDay: number; endTime: string; rates: Record<string, number> }
export type Spawn = { map: string; creature: string; areas: string[]; rarity: 'rare' | 'normal' | 'common' }
export type Config = {
  id: string
  name: string
  installDir: string
  branch: string
  map: string
  sessionName: string
  adminPassword: string
  joinPassword: string
  port: number
  rconPort: number
  maxPlayers: number
  platforms: string[] | null
  battlEye: boolean
  clusterId: string
  noTransferFrom: boolean
  chatRelay: boolean
  event: string
  altSaveDir: string
  flags: string[] | null
  extraArgs: string
  mods: Mod[] | null
  schedules: Schedule[] | null
  boosts: Boost[] | null
  spawns: Spawn[] | null
  autoStart: boolean
  restartOnCrash: boolean
  autoUpdate: 'off' | 'empty' | 'always'
  warnMinutes: number
  backupOnStop: boolean
  backupKeep: number
  playerMap: boolean
}
export type Status = 'stopped' | 'starting' | 'running' | 'stopping' | 'crashed'
export type Server = Config & {
  picture: string
  status: Status
  operation: { name: string; detail: string; percent: number } | null
  error: string
  installed: boolean
  build: string
  switchDue: boolean
  players: Player[]
  history: { t: number; cpu: number; rss: number; players: number }[]
  restartNeeded: boolean
  modsDue: number[]
  startedAt?: string
}
export type Branch = { name: string; build: string; note: string; updated: number }
export type Host = {
  os: string
  cpu: number
  cores: number
  memUsed: number
  memTotal: number
  diskFree: number
  diskTotal: number
  branches: Branch[] | null
  address: string
  mapUrl: string
  mapError: string
  appUpdate: string
  appUrl: string
}
export type Line = { n: number; time: string; source: string; text: string }
export type Entry = { section: string; key: string; value: string }
export type Backup = { file: string; time: string; size: number; reason: string }
export type CFMod = {
  id: number
  name: string
  summary: string
  author: string
  logo: string
  url: string
  downloads: number
  updated: string
  categories: string[]
  size: number
  screenshots: string[]
}
export type MapView = {
  id: string
  name: string
  map: string
  running: boolean
  age: number
  layers: { name: string; picture: string }[]
  players: { name: string; layer: number; x: number; y: number; lat: number; lon: number }[]
}
export type Webhook = { id: string; name: string; url: string; enabled: boolean; events: string[]; servers: string[] }
export type Settings = {
  serversDir: string
  backupDir: string
  clusterDir: string
  steamcmdDir: string
  protonVersion: string
  protonPath: string
  wineD3D: boolean
  curseforgeKey: string
  webhooks: Webhook[]
  mapPort: number
  mapPublic: boolean
  appCheckOff: boolean
  hasPassword: boolean
}

export const call = <T = unknown,>(method: string, path: string, body?: unknown) =>
  send<T>(method, path, body === undefined ? undefined : JSON.stringify(body), 'application/json')
export const upload = (path: string, file: Blob) => send('PUT', path, file, file.type)

async function send<T>(method: string, path: string, body: BodyInit | undefined, type: string): Promise<T> {
  let res: Response
  try {
    res = await fetch('/api' + path, {
      method,
      headers: body === undefined ? {} : { 'Content-Type': type },
      body,
    })
  } catch {
    throw new Error("Can't reach the manager. Check that it is still running.")
  }
  const data = await res.json().catch(() => null)
  if (res.status === 401) window.dispatchEvent(new Event('signed-out'))
  if (!res.ok) throw new Error(data?.error ?? `The manager replied ${res.status}`)
  return data as T
}
export const get = <T,>(path: string) => call<T>('GET', path)
export const post = <T = unknown,>(path: string, body?: unknown) => call<T>('POST', path, body)
export const put = <T = unknown,>(path: string, body: unknown) => call<T>('PUT', path, body)
export const act = (id: string, action: string, query = '') => post(`/servers/${id}/do/${action}${query}`)
