import { useEffect, useRef, useState } from 'preact/hooks'
import { act, call, get, put, type Config, type Server } from '../api'
import { flags, maps, platforms } from '../catalog'
import { useApp } from '../state'
import { isUp } from '../status'
import { VersionPicker } from '../version'
import { ask, attempt, Dialog, Field, go, Num, same, SaveBar, Secret, Section, Switch, Text } from '../ui'

const keys = [
  'name', 'installDir', 'branch', 'map', 'sessionName', 'adminPassword', 'joinPassword', 'port', 'rconPort', 'maxPlayers', 'platforms', 'battlEye',
  'event', 'altSaveDir', 'flags', 'extraArgs', 'autoStart', 'restartOnCrash', 'autoUpdate', 'warnMinutes',
  'backupOnStop', 'backupKeep', 'notify',
] as const
type Form = Pick<Config, (typeof keys)[number]>
const pick = (s: Server) => Object.fromEntries(keys.map((k) => [k, s[k]])) as Form

function RemoveDialog({ server: s, onClose }: { server: Server; onClose: () => void }) {
  const [files, setFiles] = useState(false)
  return (
    <Dialog title={`Remove ${s.name}?`} onClose={onClose}>
      <p>The manager forgets this server. Its backups stay on disk.</p>
      <Switch on={files} onChange={setFiles} label="Also delete the game files and the world" help="Only possible for servers the manager installed itself." />
      <footer>
        <button onClick={onClose}>Cancel</button>
        <button
          class="danger"
          onClick={async () => {
            if (await attempt(() => call('DELETE', `/servers/${s.id}?files=${files}`), 'Server removed')) go('/')
          }}
        >
          {files ? 'Remove and delete files' : 'Remove'}
        </button>
      </footer>
    </Dialog>
  )
}

export function Setup({ server: s }: { server: Server }) {
  const saved = pick(s)
  const [f, setF] = useState(saved)
  const [removing, setRemoving] = useState(false)
  const [args, setArgs] = useState<string[] | null>(null)
  const { host } = useApp()
  const base = useRef(saved)
  useEffect(() => {
    if (same(f, base.current)) setF(saved)
    base.current = saved
  }, [JSON.stringify(saved)])
  const set = (p: Partial<Form>) => setF({ ...f, ...p })
  const known = maps.some((m) => m.id === f.map)
  const [custom, setCustom] = useState(!known)
  const has = (id: string) => (f.flags ?? []).includes(id)

  return (
    <>
      <Section title="Identity">
        <div class="fields">
          <Field label="Name in this app">
            <Text value={f.name} onChange={(name) => set({ name })} />
          </Field>
          <Field label="Name in the server browser">
            <Text value={f.sessionName} onChange={(sessionName) => set({ sessionName })} maxLength={63} />
          </Field>
          <Field label="Map" help={custom ? 'The level name from the mod page. Add the map mod under Mods too.' : undefined}>
            <span class="row">
              <select
                aria-label="Map"
                value={custom ? '' : f.map}
                onChange={(e) => {
                  const v = e.currentTarget.value
                  setCustom(!v)
                  if (v) set({ map: v })
                }}
              >
                {maps.map((m) => (
                  <option key={m.id} value={m.id}>
                    {m.name}
                  </option>
                ))}
                <option value="">Another map</option>
              </select>
              {custom && <Text value={f.map} onChange={(map) => set({ map })} aria-label="Level name" />}
            </span>
          </Field>
          <Field label="Player slots">
            <Num value={f.maxPlayers} onChange={(maxPlayers) => set({ maxPlayers })} min={1} max={255} />
          </Field>
          <Field label="Admin password">
            <Secret value={f.adminPassword} onChange={(adminPassword) => set({ adminPassword })} />
          </Field>
          <Field label="Join password" help="Leave empty for a public server.">
            <Secret value={f.joinPassword} onChange={(joinPassword) => set({ joinPassword })} />
          </Field>
        </div>
      </Section>

      <Section title="Server version" note="The manager downloads the ARK server from Steam, so you never need to fetch it yourself.">
        <VersionPicker value={f.branch} onChange={(branch) => set({ branch })} />
      </Section>

      <Section title="Network">
        <div class="fields">
          <Field label="Game port (UDP)" help="Forward this one on your router and firewall.">
            <Num value={f.port} onChange={(port) => set({ port })} />
          </Field>
          <Field label="RCON port (TCP)" help="Used by the manager. Don't open it to the internet.">
            <Num value={f.rconPort} onChange={(rconPort) => set({ rconPort })} />
          </Field>
        </div>
        <fieldset>
          <legend>Who can join</legend>
          <div class="checks">
            {platforms.map((p) => (
              <Switch
                key={p.id}
                label={p.name}
                on={(f.platforms ?? []).includes(p.id)}
                onChange={(on) => {
                  const now = (f.platforms ?? []).filter((x) => x !== p.id && (p.id === 'ALL' ? !on : x !== 'ALL'))
                  set({ platforms: on ? [...now, p.id] : now })
                }}
              />
            ))}
          </div>
        </fieldset>
        <Switch label="BattlEye anti-cheat" help={host?.os === 'windows' ? undefined : "BattlEye doesn't run under Proton, so players can't join a Linux server with this on."} on={f.battlEye} onChange={(battlEye) => set({ battlEye })} />
      </Section>

      <Section title="Cluster" note={s.clusterId ? `Part of ${s.clusterId}. Players can travel between its servers.` : 'Link servers so players can travel between them.'}>
        <button onClick={() => go('/clusters')}>{s.clusterId ? 'Manage clusters' : 'Set up a cluster'}</button>
      </Section>

      <Section title="Keeping it running">
        <Switch label="Start with the manager" on={f.autoStart} onChange={(autoStart) => set({ autoStart })} />
        <Switch label="Restart after a crash" help="Stops trying after 4 crashes in 15 minutes." on={f.restartOnCrash} onChange={(restartOnCrash) => set({ restartOnCrash })} />
        <Switch label="Back up when it stops" on={f.backupOnStop} onChange={(backupOnStop) => set({ backupOnStop })} />
        <div class="fields">
          <Field label="Game and mod updates" help="Mod updates are only noticed with a CurseForge key.">
            <select value={f.autoUpdate} onChange={(e) => set({ autoUpdate: e.currentTarget.value as Form['autoUpdate'] })}>
              <option value="off">Only when I say so</option>
              <option value="empty">Automatically when nobody is online</option>
              <option value="always">Automatically, after warning players</option>
            </select>
          </Field>
          <Field label="Minutes of warning" help="Before a stop or restart, if anyone is online.">
            <Num value={f.warnMinutes} onChange={(warnMinutes) => set({ warnMinutes })} min={0} max={120} />
          </Field>
          <Field label="Backups to keep">
            <Num value={f.backupKeep} onChange={(backupKeep) => set({ backupKeep })} min={1} />
          </Field>
        </div>
      </Section>

      <Section title="Discord messages" note="Set the webhook under Settings.">
        <div class="checks">
          {([['start', 'Server online'], ['stop', 'Server stopped'], ['crash', 'Server crashed'], ['update', 'Game updated'], ['players', 'Players join and leave']] as const).map(([k, name]) => (
            <Switch key={k} label={name} on={f.notify[k]} onChange={(v) => set({ notify: { ...f.notify, [k]: v } })} />
          ))}
        </div>
      </Section>

      <Section title="Launch options" side={<button onClick={() => attempt(async () => setArgs(await get<string[]>(`/servers/${s.id}/command`)))}>Show launch command</button>}>
        <div class="checks two">
          {flags.map((x) => (
            <Switch key={x.id} label={x.name} help={x.help} on={has(x.id)} onChange={(on) => set({ flags: on ? [...(f.flags ?? []), x.id] : (f.flags ?? []).filter((y) => y !== x.id) })} />
          ))}
        </div>
        <div class="fields">
          <Field label="Seasonal event" help="Such as WinterWonderland or Easter. Leave empty for none.">
            <Text value={f.event} onChange={(event) => set({ event })} />
          </Field>
          <Field label="Save folder" help="Leave empty for the game's own. A different folder starts a new world.">
            <Text value={f.altSaveDir} onChange={(altSaveDir) => set({ altSaveDir })} placeholder="SavedArks" />
          </Field>
          <Field label="Extra launch arguments" wide help="Added as you type them, such as -culture=en or ?EventColorsChanceOverride=0.1">
            <Text class="mono" value={f.extraArgs} onChange={(extraArgs) => set({ extraArgs })} />
          </Field>
        </div>
      </Section>

      <Section title="Files">
        <Field label="Install folder" wide help="Changing this doesn't move any files.">
          <Text class="mono" value={f.installDir} onChange={(installDir) => set({ installDir })} />
        </Field>
      </Section>

      <Section title="If something goes wrong">
        <div class="row wrap">
          <button
            disabled={s.status === 'stopped' && !s.operation}
            onClick={async () => {
              const ok = await ask({ title: 'Close the game by force?', body: 'Anything since the last save is lost. Use this only when Stop does not work.', action: 'Close by force', danger: true })
              if (ok) attempt(() => act(s.id, 'kill'))
            }}
          >
            Close by force
          </button>
          <button class="danger" disabled={isUp(s) || !!s.operation} title={isUp(s) ? 'Stop the server first' : undefined} onClick={() => setRemoving(true)}>
            Remove server
          </button>
        </div>
      </Section>

      <SaveBar show={!same(f, saved)} onReset={() => (setF(saved), setCustom(!maps.some((m) => m.id === saved.map)))} onSave={() => attempt(() => put(`/servers/${s.id}`, f), 'Server setup saved')} />
      {removing && <RemoveDialog server={s} onClose={() => setRemoving(false)} />}
      {args && (
        <Dialog title="Launch command" onClose={() => setArgs(null)} wide>
          <p class="muted">What the manager passes to the game, from the settings you last saved.</p>
          <pre>{args.join('\n')}</pre>
        </Dialog>
      )}
    </>
  )
}
