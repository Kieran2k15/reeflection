import { useEffect, useState } from 'react'
import { Link, Navigate, NavLink, Route, Routes, useNavigate } from 'react-router'
import { getDiveConfig, getMe, signOut, type DiveConfig, type User } from './api'
import { Logo } from './components/Logo'
import UserMenu from './components/UserMenu'
import Summary from './pages/Summary'
import Stats from './pages/Stats'
import Trips from './pages/Trips'
import TripPage from './pages/TripPage'
import DiveList from './pages/DiveList'
import DivePage from './pages/DivePage'
import SignIn from './pages/SignIn'
import Footer from './components/Footer'
import AddDive from './pages/AddDive'
import PhotosPage from './pages/PhotosPage'

export default function App() {

  // Possible states:
  // undefined = still checking
  // null = signed out
  // User = signed in
  const [user, setUser] = useState<User | null | undefined>(undefined)
  const [signOutError, setSignOutError] = useState('')
  const [diveConfig, setDiveConfig] = useState<DiveConfig | null>(null)

  const navigate = useNavigate()

  useEffect(() => {
    getMe()
      .then(setUser)
      .catch(() => setUser(null))
  }, [])

  // Load the dive config once signed in
  useEffect(() => {
    if (!user) return
    getDiveConfig()
      .then(setDiveConfig)
      .catch(() => setDiveConfig(null))
  }, [user?.rktube_id])

  // Only show the sign-in page once the API has actually signed us out.
  // Otherwise a refresh would quietly sign us straight back in
  async function handleSignOut() {

    setSignOutError('')

    try {

      await signOut()

      // Back to the home page first
      // Updates the address bar
      navigate('/', { replace: true })
      setUser(null)
    } catch {
      setSignOutError("Couldn't sign out")
    }
  }

  if (user === undefined) {
    return <p className="page-status">Loading...</p>
  }

  if (user === null) {
    return (
      <>
        <SignIn onDemo={setUser} />
        <Footer />
      </>
    )
  }

  // Read-only session
  // Used to show/hide UI elements
  const readOnly = user.read_only === true

  return (
    <>
      {/* DEMO BANNER */}
      {readOnly && (
        <div className="banner">
          You're looking around {user.name}'s dives.{' '}
          <button className="link-button" onClick={handleSignOut}>Sign in</button> to log your own.
        </div>
      )}

      {/* HEADER */}
      <header className="topbar">
        <div className="topbar-inner">
          <Link to="/" className="brand">
            <Logo height={28} />
          </Link>

          {/* HEADER CONTENT */}
          {/* NavLink adds class="active" to the link for the current page */}
          <nav className="nav">
            <NavLink to="/summary">Summary</NavLink>
            <NavLink to="/dives">Dives</NavLink>
            <NavLink to="/trips">Trips</NavLink>
            <NavLink to="/photos">Photos</NavLink>
            <NavLink to="/stats">Stats</NavLink>
          </nav>

          {/* Upload dives (not "Add": that's a trip's button, for putting dives in it), then the account menu, on the right */}
          <div className="account">
            {signOutError && <span className="error">{signOutError}</span>}
            {!readOnly && <Link to="/add" className="button button-small">Upload dives</Link>}
            <UserMenu user={user} readOnly={readOnly} onSignOut={handleSignOut} />
          </div>
        </div>
      </header>

      {/* PAGES - One route per page */}
      <main className="page">
        <Routes>
          {/* Home goes to the Summary page */}
          <Route path="/" element={<Navigate to="/summary" replace />} />
          <Route path="/summary" element={<Summary user={user} mapsKey={diveConfig?.google_maps_javascript_api_key ?? ''} />} />
          <Route path="/stats" element={<Stats user={user} />} />
          <Route path="/trips" element={<Trips readOnly={readOnly} />} />
          <Route path="/trips/:id" element={<TripPage mapsKey={diveConfig?.google_maps_javascript_api_key ?? ''} readOnly={readOnly} />} />
          <Route path="/dives" element={<DiveList mapsKey={diveConfig?.google_maps_javascript_api_key ?? ''} readOnly={readOnly} />} />
          <Route path="/dives/:id" element={<DivePage mapsKey={diveConfig?.google_maps_javascript_api_key ?? ''} readOnly={readOnly} />} />
          <Route path="/photos" element={<PhotosPage readOnly={readOnly} />} />
          <Route path="/add" element={readOnly ? <Navigate to="/summary" replace /> : <AddDive mapsKey={diveConfig?.google_maps_javascript_api_key ?? ''} />} />
          {/* The old address, ex. a bookmark */}
          <Route path="/upload" element={<Navigate to="/add" replace />} />
          <Route path="*" element={<NotFound />} />
        </Routes>
      </main>

      <Footer />
    </>
  )
}

function NotFound() {
  return (
    <div className="empty">
      <p>Page not found.</p>
      <Link to="/dives">Back to your dives</Link>
    </div>
  )
}
