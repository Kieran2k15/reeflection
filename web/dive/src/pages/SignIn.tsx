import { useState } from 'react'
import { signInURL, startDemo, type User } from '../api'
import GoogleSignInButton from '../components/GoogleSignInButton'
import LandingDive from '../components/LandingDive'
import { Logo } from '../components/Logo'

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

        <h1 className="signin-headline">Learn from every dive.</h1>
        <p className="signin-lede">
          Upload the logs from your dive computer. REEFlection flags fast ascents, missed safety stops and deco,
          and AI reflections help you improve, dive by dive over time.
        </p>

        <div className="signin-actions">

          {/* Kicks off Google auth flow. Comes back to the page you were on */}
          <GoogleSignInButton href={signInURL(window.location.href)} />

          {/* Demo sign-in: a read-only look at the demo diver's log */}
          <button className="button button-secondary signin-demo" onClick={handleDemo} disabled={busy}>
            {busy ? 'Starting demo...' : 'Explore a demo'}
          </button>
        </div>

        {/* Error string */}
        {error && <p className="error">Couldn't start the demo: {error}</p>}

      </div>

      <LandingDive />

      <p className="muted signin-beta">REEFlection is in beta, so expect rough edges and changes.</p>
    </main>
  )
}
