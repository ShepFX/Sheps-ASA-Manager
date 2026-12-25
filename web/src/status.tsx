import { useState } from 'preact/hooks'
import { act, type Server } from './api'
import { useMay } from './state'
import { attempt, Dialog, Field, Num, Switch, toast } from './ui'

export function statusText(s: Server) {
  if (!s.installed && !s.operation) return 'Not installed'
  if (s.operation && s.status !== 'running') return s.operation.name
  return { stopped: 'Stopped', starting: 'Starting', running: 'Running', stopping: 'Stopping', crashed: 'Crashed' }[s.status]
}
export const isUp = (s: Server) => s.status === 'running' || s.status === 'starting'

function StopDialog({ server: s, restart, onClose }: { server: Server; restart: boolean; onClose: () => void }) {
  const [warn, setWarn] = useState(s.players.length ? s.warnMinutes : 0)
  const [update, setUpdate] = useState(false)
  const n = s.players.length
  return (
    <Dialog title={`${restart ? 'Restart' : 'Stop'} ${s.name}?`} onClose={onClose}>
      <p>
        The world is saved first. {n ? `${n} player${n > 1 ? 's are' : ' is'} online and will see a countdown in chat.` : 'Nobody is online, so it happens straight away.'}
      </p>
      {n > 0 && (
        <Field label="Minutes of warning">
          <Num value={warn} onChange={setWarn} min={0} max={120} />
        </Field>
      )}
      {restart && <Switch on={update} onChange={setUpdate} label="Update the game while it is down" />}
      <footer>
        <button onClick={onClose}>Cancel</button>
        <button
          class="primary"
          onClick={async () => {
            if (await attempt(() => act(s.id, restart ? 'restart' : 'stop', `?warn=${warn}&update=${update}`))) onClose()
          }}
        >
          {restart ? 'Restart' : 'Stop'}
        </button>
      </footer>
    </Dialog>
  )
}

/** The buttons that make sense for what the server is doing right now. */
export function Actions({ server: s, compact }: { server: Server; compact?: boolean }) {
  const [dialog, setDialog] = useState<'stop' | 'restart' | null>(null)
  const may = useMay()
  const run = (action: string, query = '') => attempt(() => act(s.id, action, query))
  if (!may('power')) return null
  if (s.operation)
    return (
      <div class="actions">
        {(may('owner') ? !['Starting', 'Backing up', 'Restoring'].includes(s.operation.name) : ['Stopping', 'Restarting', 'Updating and restarting'].includes(s.operation.name)) && s.status !== 'stopping' && (
          <button onClick={() => run('cancel')}>Cancel</button>
        )}
      </div>
    )
  return (
    <div class="actions">
      {!s.installed ? (
        may('owner') && (
          <button class="primary" onClick={() => run('install')}>
            Install
          </button>
        )
      ) : isUp(s) ? (
        <>
          <button onClick={() => setDialog('restart')}>Restart</button>
          <button onClick={() => setDialog('stop')}>Stop</button>
        </>
      ) : (
        <>
          {!compact && may('owner') && (
            <button onClick={() => run('install', '?validate=true').then((ok) => ok && toast('Checking the game files'))}>Update and verify</button>
          )}
          <button class="primary" onClick={() => run('start')}>
            Start
          </button>
        </>
      )}
      {dialog && <StopDialog server={s} restart={dialog === 'restart'} onClose={() => setDialog(null)} />}
    </div>
  )
}

export function Progress({ server: s }: { server: Server }) {
  const o = s.operation
  if (!o) return null
  return (
    <div class="operation" role="status">
      <span>
        {o.name}
        {o.detail && `: ${o.detail.charAt(0).toLowerCase()}${o.detail.slice(1)}`}
      </span>
      {o.percent >= 0 && <span>{o.percent.toFixed(0)}%</span>}
      {o.percent >= 0 ? <progress max={100} value={o.percent} /> : <progress />}
    </div>
  )
}
