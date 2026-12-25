import { render } from 'preact'
import { useEffect, useState } from 'preact/hooks'
import { get, post } from './api'
import { mapOf } from './catalog'
import { Clusters } from './pages/clusters'
import { Home } from './pages/home'
import { NewServer } from './pages/new'
import { ServerPage } from './pages/server'
import { SettingsPage } from './pages/settings'
import { connect, useApp, usePath } from './state'
import './style.css'
import { Asker, attempt, bytes, Field, Icon, Link, Secret, Text, Toasts } from './ui'
import { statusText } from './status'

function SignIn({ setup, done }: { setup: boolean; done: () => void }) {
  const [code, setCode] = useState('')
  const [password, setPassword] = useState('')
  return (
    <form
      class="signin"
      onSubmit={async (e) => {
        e.preventDefault()
        if (await attempt(() => post(setup ? '/setup' : '/login', { code, password }))) done()
      }}
    >
      <h1>Shep's ASA Manager</h1>
      {setup && (
        <>
          <p>Choose a password to finish setting up. The setup code is in the manager's output on the server.</p>
          <Field label="Setup code">
            <Text value={code} onChange={setCode} autofocus />
          </Field>
        </>
      )}
      <Field label={setup ? 'New password' : 'Password'}>
        <Secret value={password} onChange={setPassword} autofocus={!setup} autocomplete={setup ? 'new-password' : 'current-password'} />
      </Field>
      <button class="primary">{setup ? 'Set password' : 'Sign in'}</button>
    </form>
  )
}

const Meter = ({ label, value, text }: { label: string; value: number; text: string }) => (
  <div class="meter">
    <span>{label}</span>
    <span>{text}</span>
    <progress max={1} value={value} class={value > 0.9 ? 'hot' : ''} aria-label={label} />
  </div>
)

function Shell() {
  const { servers, host, online, version } = useApp()
  const path = usePath()
  const [menu, setMenu] = useState(false)
  const [adding, setAdding] = useState(false)
  useEffect(() => connect(), [])
  useEffect(() => setMenu(false), [path])

  const [, root, id, tab] = path.split('/')
  const server = servers?.find((s) => s.id === id)
  let page
  if (!servers) page = <p class="loading">Connecting</p>
  else if (root === 'settings') page = <SettingsPage />
  else if (root === 'clusters') page = <Clusters />
  else if (root === 'server' && server) page = <ServerPage key={id} server={server} tab={tab || 'overview'} />
  else page = <Home onAdd={() => setAdding(true)} />

  return (
    <div class="shell">
      <aside class={menu ? 'open' : ''}>
        <div class="brand">
          <img src="/icon.svg" alt="" width="26" height="26" />
          <strong>Shep's ASA Manager</strong>
          <button class="icon menu" aria-label="Menu" aria-expanded={menu} onClick={() => setMenu(!menu)}>
            <Icon name="menu" />
          </button>
        </div>
        <nav>
          <Link to="/" current={!root}>
            <Icon name="home" /> All servers
          </Link>
          <Link to="/clusters" current={root === 'clusters'}>
            <Icon name="link" /> Clusters
          </Link>
          <ul>
            {servers?.map((s) => (
              <li key={s.id}>
                <Link to={'/server/' + s.id} current={s.id === id}>
                  <i class={'dot ' + s.status} />
                  <span>
                    <b>{s.name}</b>
                    <small>
                      {mapOf(s.map).name}, {statusText(s).toLowerCase()}
                    </small>
                  </span>
                </Link>
              </li>
            ))}
          </ul>
          <button class="quiet" onClick={() => setAdding(true)}>
            <Icon name="plus" /> Add a server
          </button>
        </nav>
        <div class="foot">
          {host && (
            <>
              <Meter label="CPU" value={host.cpu / 100} text={`${Math.round(host.cpu)}%`} />
              <Meter label="Memory" value={host.memUsed / host.memTotal} text={`${bytes(host.memUsed)} of ${bytes(host.memTotal)}`} />
              <Meter label="Disk" value={1 - host.diskFree / host.diskTotal} text={`${bytes(host.diskFree)} free`} />
            </>
          )}
          <Link to="/settings" current={root === 'settings'}>
            <Icon name="gear" /> Settings
          </Link>
          <small>{version === 'dev' ? 'Development build' : version}</small>
        </div>
      </aside>
      <main>
        {!online && <div class="notice bad">Lost contact with the manager. Reconnecting.</div>}
        {page}
      </main>
      {adding && <NewServer onClose={() => setAdding(false)} />}
    </div>
  )
}

function App() {
  const [state, setState] = useState('')
  const check = () => attempt(async () => setState((await get<{ state: string }>('/session')).state))
  useEffect(() => {
    check()
    addEventListener('signed-out', check)
    return () => removeEventListener('signed-out', check)
  }, [])
  return (
    <>
      {state === 'ok' ? <Shell /> : state ? <SignIn setup={state === 'setup'} done={check} /> : null}
      <Toasts />
      <Asker />
    </>
  )
}

render(<App />, document.getElementById('app')!)
