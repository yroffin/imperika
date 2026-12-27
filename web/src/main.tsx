import { StrictMode, useEffect, useState } from 'react'
import { createRoot } from 'react-dom/client'
import { refreshSession, signOut } from './api/auth'
import { fetchMe, isRefused, pb } from './api/client'
import type { Me } from './api/contract'
import './index.css'
import { t } from './i18n'
import { Admin } from './screens/Admin'
import { Game } from './screens/Game'
import { SignIn } from './screens/SignIn'

const version = import.meta.env.VITE_APP_VERSION ?? 'dev'

type Session = Me | 'loading' | 'out' | 'refused'

function App() {
  const [session, setSession] = useState<Session>(pb.authStore.isValid ? 'loading' : 'out')
  const refuse = () => { signOut(); setSession('refused') }

  useEffect(() => {
    if (session !== 'loading') return
    let retry: ReturnType<typeof setTimeout> | undefined
    let left = false
    const enter = async () => {
      try {
        await refreshSession()
        const me = await fetchMe()
        if (!left) setSession(me)
      } catch (error) {
        if (left) return
        if (isRefused(error)) refuse()
        else retry = setTimeout(enter, 3000) // the server restarts
      }
    }
    void enter()
    return () => { left = true; clearTimeout(retry) }
  }, [session])

  if (session === 'loading') return <p className="signin" role="status">{t.connecting}</p>
  if (session === 'out' || session === 'refused') return <SignIn refused={session === 'refused'} onDone={() => setSession('loading')} />
  return location.pathname === '/admin' && session.admin ? <Admin onRefused={refuse} /> : <Game me={session} version={version} onRefused={refuse} />
}

createRoot(document.getElementById('root')!).render(<StrictMode><App /></StrictMode>)
