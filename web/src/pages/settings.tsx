import { useEffect, useState } from 'preact/hooks'
import { get, post, put, type Settings } from '../api'
import { useApp } from '../state'
import { Helpers } from '../helpers'
import { Webhooks } from '../webhooks'
import { attempt, Field, Num, same, SaveBar, Secret, Section, Switch, Text } from '../ui'

function Password({ has, onDone }: { has: boolean; onDone: () => void }) {
  const [current, setCurrent] = useState('')
  const [password, setPassword] = useState('')
  return (
    <Section title="Password" note={has ? 'Changing it signs out every other browser.' : 'Without one, the manager only answers a browser on the same machine.'}>
      <form
        onSubmit={async (e) => {
          e.preventDefault()
          if (await attempt(() => post('/password', { current, password }), 'Password saved')) {
            setCurrent('')
            setPassword('')
            onDone()
          }
        }}
      >
        <div class="fields">
          {has && (
            <Field label="Current password">
              <Secret value={current} onChange={setCurrent} autocomplete="current-password" />
            </Field>
          )}
          <Field label="New password" help="At least 8 characters.">
            <Secret value={password} onChange={setPassword} />
          </Field>
        </div>
        <div class="row">
          <button>{has ? 'Change password' : 'Set password'}</button>
          {has && (
            <button type="button" onClick={async () => (await attempt(() => post('/logout'))) && dispatchEvent(new Event('signed-out'))}>
              Sign out
            </button>
          )}
        </div>
      </form>
    </Section>
  )
}

export function SettingsPage() {
  const { host, servers, version } = useApp()
  const [saved, setSaved] = useState<Settings | null>(null)
  const [f, setF] = useState<Settings | null>(null)
  const [theme, setTheme] = useState(localStorage.getItem('theme') ?? '')
  const load = () =>
    attempt(async () => {
      const s = await get<Settings>('/settings')
      setSaved(s)
      setF(s)
    })
  useEffect(() => void load(), [])
  if (!f || !saved) return null
  const set = (p: Partial<Settings>) => setF({ ...f, ...p })
  return (
    <>
      <div class="page-head">
        <h1>Settings</h1>
      </div>
      <Section title="Mods" note="CurseForge doesn't allow keys to be shared, so each person running the manager uses their own.">
        <Field
          label="CurseForge API key"
          wide
          help={
            <>
              Free, from the{' '}
              <a href="https://console.curseforge.com/" target="_blank" rel="noreferrer">
                CurseForge developer console
              </a>
              . It stays on this machine.
            </>
          }
        >
          <Secret value={f.curseforgeKey} onChange={(curseforgeKey) => set({ curseforgeKey })} />
        </Field>
      </Section>
      <Webhooks list={f.webhooks} servers={servers ?? []} onChange={(webhooks) => set({ webhooks })} />
      <Section title="Player map" note="Turn the map on in each server's Map tab. It has its own address, so you can share it without giving access to the manager.">
        <div class="fields">
          <Field label="Port">
            <Num min={1024} max={65535} value={f.mapPort} onChange={(mapPort) => set({ mapPort })} />
          </Field>
        </div>
        <Switch
          label="Let people outside your network open it"
          help="Anyone who finds the address sees where every player is. You also need to forward the port on your router."
          on={f.mapPublic}
          onChange={(mapPublic) => set({ mapPublic })}
        />
      </Section>
      <Section title="Updates">
        {host?.appUpdate && (
          <p>
            Version {host.appUpdate} of the manager is out.{' '}
            <a href={host.appUrl} target="_blank" rel="noreferrer">
              See what's new and download it
            </a>
          </p>
        )}
        <Switch
          label="Tell me when a new version of the manager is out"
          help={/^\d/.test(version) ? 'Asks GitHub twice a day.' : 'Asks GitHub twice a day. This is a development build, so it has no version to compare.'}
          on={!f.appCheckOff}
          onChange={(on) => set({ appCheckOff: !on })}
        />
        <button onClick={() => attempt(() => post('/updates'), 'Finished checking for updates')}>Check for updates now</button>
      </Section>
      <Section title="Appearance">
        <div class="choice" role="group" aria-label="Theme">
          {[['', 'Match my device'], ['dark', 'Dark'], ['light', 'Light']].map(([id, name]) => (
            <button
              key={id}
              aria-pressed={theme === id}
              onClick={() => {
                setTheme(id)
                if (id) {
                  localStorage.setItem('theme', id)
                  document.documentElement.dataset.theme = id
                } else {
                  localStorage.removeItem('theme')
                  delete document.documentElement.dataset.theme
                }
              }}
            >
              {name}
            </button>
          ))}
        </div>
      </Section>
      <Password has={saved.hasPassword} onDone={load} />
      <Helpers hasPassword={saved.hasPassword} />
      <Section title="Folders" note="Changes apply to new servers and files. Nothing is moved.">
        {([['serversDir', 'New servers'], ['backupDir', 'Backups'], ['clusterDir', 'Cluster transfers'], ['steamcmdDir', 'SteamCMD']] as const).map(([k, name]) => (
          <Field key={k} label={name} wide>
            <Text class="mono" value={f[k]} onChange={(v) => set({ [k]: v })} />
          </Field>
        ))}
      </Section>
      {host?.os !== 'windows' && (
        <Section title="Proton" note="ARK has no Linux server, so the Windows one runs through GE-Proton. It is downloaded the first time a server starts.">
          <div class="fields">
            <Field label="Version">
              <Text value={f.protonVersion} onChange={(protonVersion) => set({ protonVersion })} />
            </Field>
            <Field label="Use my own Proton instead" help="Full path of its proton script.">
              <Text class="mono" value={f.protonPath} onChange={(protonPath) => set({ protonPath })} />
            </Field>
          </div>
          <Switch label="Use WineD3D and DirectX 11" help="Try this if the server closes straight after starting on a machine without a graphics card." on={f.wineD3D} onChange={(wineD3D) => set({ wineD3D })} />
        </Section>
      )}
      <p class="help">
        Shep's ASA Manager is free to use, change and share.{' '}
        <a href="/licences.txt" target="_blank" rel="noreferrer">
          Licences
        </a>
      </p>
      <SaveBar show={!same(f, saved)} onReset={() => setF(saved)} onSave={async () => (await attempt(() => put('/settings', f), 'Settings saved')) && load()} />
    </>
  )
}
