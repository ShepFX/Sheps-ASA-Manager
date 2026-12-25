import { useEffect, useState } from 'preact/hooks'
import { get, put, type Entry, type Server } from '../api'
import { mapOf } from '../catalog'
import { useApp } from '../state'
import { isUp, statusText } from '../status'
import { ask, attempt, Dialog, Empty, Field, Link, Section, Switch, Text } from '../ui'
import { MapTile } from './home'

const cargo = [
  { id: 'Survivors', name: 'Characters' },
  { id: 'Dinos', name: 'Creatures' },
  { id: 'Items', name: 'Items' },
]
const keysFor = (id: string) => [`PreventDownload${id}`, `PreventUpload${id}`]

function EditCluster({ id, servers, onClose }: { id: string; servers: Server[]; onClose: () => void }) {
  const [name, setName] = useState(id)
  const [members, setMembers] = useState(servers.filter((s) => id && s.clusterId === id).map((s) => s.id))
  const taken = name !== id && servers.some((s) => s.clusterId === name)
  const valid = /^[A-Za-z0-9_-]+$/.test(name) && !taken
  const old = servers.find((s) => id && s.clusterId === id)
  const save = async () => {
    if (id && name !== id) {
      const ok = await ask({
        title: 'Change the cluster ID?',
        body: 'Anything players have uploaded but not yet downloaded stays with the old ID and becomes unreachable.',
        action: 'Change it',
        danger: true,
      })
      if (!ok) return
    }
    const ok = await attempt(async () => {
      for (const s of servers) {
        const wants = members.includes(s.id)
        if (wants && s.clusterId !== name) await put(`/servers/${s.id}`, { clusterId: name, noTransferFrom: old?.noTransferFrom ?? true, chatRelay: old?.chatRelay ?? false })
        else if (!wants && id && s.clusterId === id) await put(`/servers/${s.id}`, { clusterId: '', chatRelay: false, noTransferFrom: false })
      }
    }, 'Cluster saved')
    if (ok) onClose()
  }
  return (
    <Dialog title={id ? `Edit ${id}` : 'New cluster'} onClose={onClose}>
      <form onSubmit={(e) => (e.preventDefault(), save())}>
        <Field label="Cluster ID" help={taken ? 'Another cluster already uses that ID.' : 'Letters, numbers, - and _. Players never see it.'}>
          <Text value={name} onChange={setName} autofocus={!id} />
        </Field>
        <fieldset>
          <legend>Servers in this cluster</legend>
          {servers.map((s) => (
            <Switch
              key={s.id}
              label={s.name}
              help={mapOf(s.map).name + (s.clusterId && s.clusterId !== id ? `, moves here from ${s.clusterId}` : '')}
              on={members.includes(s.id)}
              onChange={(on) => setMembers(on ? [...members, s.id] : members.filter((m) => m !== s.id))}
            />
          ))}
        </fieldset>
        <footer>
          <button type="button" onClick={onClose}>
            Cancel
          </button>
          <button class="primary" disabled={!valid || (!id && !members.length)}>
            {id ? 'Save' : 'Create cluster'}
          </button>
        </footer>
      </form>
    </Dialog>
  )
}

function ClusterView({ id, members, onEdit }: { id: string; members: Server[]; onEdit: () => void }) {
  const [blocked, setBlocked] = useState<Record<string, boolean> | null>(null)
  const ids = members.map((s) => s.id).join()
  const load = () =>
    attempt(async () => {
      const off: Record<string, boolean> = {}
      for (const s of members) {
        const { entries } = await get<{ entries: Entry[] }>(`/servers/${s.id}/ini/gus`)
        for (const e of entries)
          for (const c of cargo) if (keysFor(c.id).some((k) => k.toLowerCase() === e.key.toLowerCase()) && e.value.toLowerCase() === 'true') off[c.id] = true
      }
      setBlocked(off)
    })
  useEffect(() => void load(), [ids])

  const all = (fn: (s: Server) => Promise<unknown>) => attempt(async () => {
    for (const s of members) await fn(s)
  })
  const allow = async (c: string, on: boolean) => {
    const entries = keysFor(c).map((key) => ({ section: 'ServerSettings', key, value: 'True' }))
    await all((s) => put(`/servers/${s.id}/ini/gus`, on ? { delete: entries } : { set: entries }))
    load()
  }
  const pending = members.filter((s) => isUp(s) && s.restartNeeded).length
  return (
    <Section
      title={id}
      note={`${members.length} server${members.length === 1 ? '' : 's'}, ${members.reduce((n, s) => n + s.players.length, 0)} players online`}
      side={<button onClick={onEdit}>Edit servers</button>}
    >
      {members.length === 1 && <div class="notice">Add a second server so players have somewhere to travel to.</div>}
      {pending > 0 && <div class="notice">Restart {pending === 1 ? 'the changed server' : `${pending} servers`} to apply your changes.</div>}
      <ul class="rows">
        {members.map((s) => (
          <li key={s.id}>
            <MapTile map={s.map} />
            <span>
              <Link to={'/server/' + s.id}>{s.name}</Link>
              <small>{mapOf(s.map).name}</small>
            </span>
            <span class={'state fixed ' + s.status}>
              <i class={'dot ' + s.status} /> {statusText(s)}
            </span>
          </li>
        ))}
      </ul>
      <div class="cluster-rules">
        <fieldset>
          <legend>Players can bring</legend>
          {blocked && cargo.map((c) => <Switch key={c.id} label={c.name} on={!blocked[c.id]} onChange={(on) => allow(c.id, on)} />)}
        </fieldset>
        <fieldset>
          <legend>Between servers</legend>
          <Switch label="Share chat" help="What players type on one server also appears on the others. Works straight away." on={members.every((s) => s.chatRelay)} onChange={(chatRelay) => all((s) => put(`/servers/${s.id}`, { chatRelay }))} />
          <Switch label="Keep outsiders' uploads out" help="Only accept transfers that started in this cluster." on={members.every((s) => s.noTransferFrom)} onChange={(noTransferFrom) => all((s) => put(`/servers/${s.id}`, { noTransferFrom }))} />
        </fieldset>
      </div>
    </Section>
  )
}

export function Clusters() {
  const servers = useApp().servers ?? []
  const [edit, setEdit] = useState<string | null>(null)
  const ids = [...new Set(servers.map((s) => s.clusterId).filter(Boolean))].sort()
  const make = (
    <button class="primary" disabled={!servers.length} onClick={() => setEdit('')}>
      New cluster
    </button>
  )
  return (
    <>
      {ids.length ? (
        <>
          <div class="page-head">
            <div>
              <h1>Clusters</h1>
              <p>Players travel between linked servers from an obelisk, a supply drop or a transmitter.</p>
            </div>
            {make}
          </div>
          {ids.map((id) => (
            <ClusterView key={id} id={id} members={servers.filter((s) => s.clusterId === id)} onEdit={() => setEdit(id)} />
          ))}
        </>
      ) : (
        <Empty title="Link your servers">
          <p>A cluster lets players take their character, creatures and items from one server to another. The manager sets up the shared storage for you.{!servers.length && ' Add a server first.'}</p>
          {make}
        </Empty>
      )}
      {edit !== null && <EditCluster id={edit} servers={servers} onClose={() => setEdit(null)} />}
    </>
  )
}
