import { useEffect, useState } from 'react'
import logo from './assets/reverta-logo.svg'

type ApiStatus = { state: 'checking' } | { state: 'up'; version: string } | { state: 'down' }

export default function App() {
  const [api, setApi] = useState<ApiStatus>({ state: 'checking' })

  useEffect(() => {
    fetch('/api/v1/version')
      .then((res) => (res.ok ? res.json() : Promise.reject(res)))
      .then((body: { laravel: string }) => setApi({ state: 'up', version: body.laravel }))
      .catch(() => setApi({ state: 'down' }))
  }, [])

  return (
    <main className="mx-auto flex min-h-svh max-w-[1200px] flex-col justify-center gap-6 px-6">
      <img src={logo} alt="Reverta" className="w-40" />

      <h1 className="font-display text-[38px] leading-[44px] font-bold tracking-[-0.02em]">
        Build on it. Hand it back.
      </h1>

      <section className="rounded-md border border-line bg-surface p-6">
        <p className="text-sm font-medium text-ink-muted">Backend API</p>
        <p className="mt-1">{describe(api)}</p>
      </section>
    </main>
  )
}

function describe(api: ApiStatus) {
  switch (api.state) {
    case 'checking':
      return 'Checking the connection.'
    case 'up':
      return `Connected. Laravel for Go ${api.version}.`
    case 'down':
      return 'Not reachable. Start the backend on port 8000.'
  }
}
