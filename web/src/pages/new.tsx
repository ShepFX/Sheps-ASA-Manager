import { useEffect, useState } from 'preact/hooks'
import { act, get, post, type Config } from '../api'
import { mapOf, maps } from '../catalog'
import { VersionPicker } from '../version'
import { attempt, Dialog, Field, go, Num, Secret, Switch, Text } from '../ui'

export function NewServer({ onClose }: { onClose: () => void }) {
  const [c, setC] = useState<Config | null>(null)
  const [existing, setExisting] = useState(false)
  const [found, setFound] = useState(false)
  const [custom, setCustom] = useState(false)
  const [busy, setBusy] = useState(false)
  const [managedDir, setManagedDir] = useState('')
  useEffect(() => {
    get<Config>('/new').then((d) => {
      setManagedDir(d.installDir)
      setC(d)
    }, () => attempt(() => get('/new')).then(onClose))
  }, [])
  if (!c) return null
  const set = (p: Partial<Config>) => setC({ ...c, ...p })

  const inspect = () =>
    attempt(async () => {
      const r = await post<{ sessionName: string; adminPassword: string; joinPassword: string }>('/inspect', { dir: c.installDir })
      setFound(true)
      set({
        sessionName: r.sessionName || c.sessionName,
        name: c.name || r.sessionName,
        adminPassword: r.adminPassword || c.adminPassword,
        joinPassword: r.joinPassword,
      })
    }, 'Server found')

  const save = async () => {
    setBusy(true)
    const mod = mapOf(c.map).mod
    const ok = await attempt(async () => {
      const { id } = await post<{ id: string }>('/servers', {
        ...c,
        sessionName: c.sessionName || c.name,
        mods: mod ? [{ id: mod, enabled: true, passive: false }] : c.mods,
      })
      if (!existing) await act(id, 'install')
      onClose()
      go('/server/' + id)
    })
    if (!ok) setBusy(false)
  }

  return (
    <Dialog title="Add a server" onClose={onClose}>
      <form
        onSubmit={(e) => {
          e.preventDefault()
          save()
        }}
      >
        <div class="choice" role="group" aria-label="Where the server comes from">
          <button type="button" aria-pressed={!existing} onClick={() => (setExisting(false), setFound(false), set({ installDir: managedDir }))}>
            Install a new one
          </button>
          <button type="button" aria-pressed={existing} onClick={() => (setExisting(true), set({ installDir: '' }))}>
            Use one I have
          </button>
        </div>
        {existing && (
          <Field label="Server folder" help="The folder that contains ShooterGame. Its world and settings are kept.">
            <span class="row">
              <Text value={c.installDir} onChange={(v) => (setFound(false), set({ installDir: v }))} />
              <button type="button" onClick={inspect}>
                Check
              </button>
            </span>
          </Field>
        )}
        <div class="fields">
          <Field label="Name" help="Also shown in the server browser. You can change either one later.">
            <Text value={c.name} onChange={(v) => set({ name: v, sessionName: found ? c.sessionName : v })} required maxLength={60} />
          </Field>
          <Field label="Map">
            {custom ? (
              <Text value={c.map} onChange={(v) => set({ map: v })} placeholder="MyMap_WP" />
            ) : (
              <select value={c.map} onChange={(e) => (e.currentTarget.value === '' ? (setCustom(true), set({ map: '' })) : set({ map: e.currentTarget.value }))}>
                {maps.map((m) => (
                  <option key={m.id} value={m.id}>
                    {m.name}
                  </option>
                ))}
                <option value="">Another map (from a mod)</option>
              </select>
            )}
          </Field>
          <Field label="Player slots">
            <Num value={c.maxPlayers} onChange={(v) => set({ maxPlayers: v })} min={1} max={255} />
          </Field>
          <Field label="Game port" help="UDP. Forward this one on your router.">
            <Num value={c.port} onChange={(v) => set({ port: v })} />
          </Field>
          <Field label="Admin password">
            <Secret value={c.adminPassword} onChange={(v) => set({ adminPassword: v })} />
          </Field>
          <Field label="Join password" help="Leave empty for a public server.">
            <Secret value={c.joinPassword} onChange={(v) => set({ joinPassword: v })} />
          </Field>
        </div>
        <VersionPicker value={c.branch} onChange={(branch) => set({ branch })} />
        <Switch on={c.autoStart} onChange={(v) => set({ autoStart: v })} label="Start this server when the manager starts" />
        <footer>
          <button type="button" onClick={onClose}>
            Cancel
          </button>
          <button class="primary" disabled={busy || (existing && !found)}>
            {existing ? 'Add server' : 'Add and install'}
          </button>
        </footer>
      </form>
    </Dialog>
  )
}
