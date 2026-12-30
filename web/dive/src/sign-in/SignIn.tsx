import { useState } from 'react'
import { Link } from 'react-router'
import { signInURL, startDemo, type User } from '../api'
import GoogleSignInButton from './GoogleSignInButton'
import LandingDive from './LandingDive'
import { Logo } from '../shared/Logo'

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

        <div className="signin-brand">
          <Logo height={56} />
          <span className="beta-badge">Beta</span>
        </div>

        <div className="signin-actions">

          {/* Kicks off Google auth flow. Comes back to the page you were on */}
          <GoogleSignInButton href={signInURL(window.location.href)} />

          {/* Demo sign-in: a read-only look at the demo diver's log */}
          <button className="button button-secondary signin-demo" onClick={handleDemo} disabled={busy}>
            {busy ? 'Starting demo...' : 'Explore a demo'}
          </button>
        </div>

        {/* Agreeing to the terms: shown next to the buttons, so signing in is agreeing */}
        <p className="muted signin-agree">
          By signing in or exploring the demo, you agree to the <Link to="/terms">Terms of use</Link> and{' '}
          <Link to="/privacy">Privacy policy</Link>.
        </p>

        {/* Error string */}
        {error && <p className="error">Couldn't start the demo: {error}</p>}

      </div>

      <LandingDive />

      <p className="muted signin-beta">REEFlection is in beta, so expect rough edges and changes.</p>
    </main>
  )
}
