import { useState } from 'react'
import { signInURL, startDemo, type User } from '../api'
import GoogleSignInButton from '../components/GoogleSignInButton'
import { Logo } from '../components/Logo'
import preview from '../assets/signin-preview.svg'
import previewDark from '../assets/signin-preview-dark.svg'

// onDemo: called with the demo user once the demo session has started
export default function SignIn({ onDemo }: { onDemo: (user: User) => void }) {

  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  // Starts a read-only demo session
  async function handleDemo() {

    setBusy(true)
    setError('')

    try {
      // Call and wait for /auth/demo call, then pass result (user) to onDemo
      onDemo(await startDemo())
    } catch (err) {
      setError((err as Error).message)
      setBusy(false)
    }
  }

  return (
    <main className="signin">
      <div className="signin-text">

        <Logo height={72} />

        {/* Kicks off Google auth flow. Comes back to the page you were on */}
        <GoogleSignInButton href={signInURL(window.location.href)} />

        {/* Demo sign-in */}
        <button className="link-button" onClick={handleDemo} disabled={busy}>
          {busy ? 'Starting demo...' : 'Or explore a demo'}
        </button>

        {/* Error string */}
        {error && <p className="error">Couldn't start the demo: {error}</p>}

      </div>

      {/* Launch page image */}
      <picture className="signin-art">
        <source srcSet={previewDark} media="(prefers-color-scheme: dark)" />
        <img src={preview} alt="" />
      </picture>
    </main>
  )
}
