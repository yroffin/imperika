import { useEffect, useState } from 'react'
import { finishSignIn, signInDemo, signInMethods, signInWithProvider } from '../api/auth'
import { t } from '../i18n'

const CALLBACK = '/auth/callback'

export function SignIn({ refused, onDone }: { refused: boolean; onDone: () => void }) {
  const [message, setMessage] = useState(refused ? t.signIn.refused : '')
  const [demo, setDemo] = useState<boolean | null>(null)

  useEffect(() => {
    if (location.pathname === CALLBACK) {
      const query = new URLSearchParams(location.search)
      history.replaceState(null, '', '/')
      finishSignIn(query).then((result) => (result === 'ok' ? onDone() : setMessage(result === 'refused' ? t.signIn.refused : t.signIn.failed)))
    }
    signInMethods().then(({ password }) => setDemo(password), () => setMessage(t.signIn.offline))
    // Once: the code of the address is good for one sign-in.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  return (
    <main className="signin">
      <h1>{t.title}</h1>
      {demo === false && (
        <button type="button" className="primary" onClick={() => signInWithProvider().catch(() => setMessage(t.signIn.failed))}>
          {t.signIn.provider}
        </button>
      )}
      {demo && (
        <form
          onSubmit={(event) => {
            event.preventDefault()
            const password = String(new FormData(event.currentTarget).get('password'))
            signInDemo(password).then(onDone, () => setMessage(t.signIn.wrongPassword))
          }}
        >
          <label>
            {t.signIn.password}
            <input name="password" type="password" autoComplete="current-password" required />
          </label>
          <button type="submit" className="primary">{t.signIn.demo}</button>
        </form>
      )}
      <p role="alert">{message}</p>
    </main>
  )
}
