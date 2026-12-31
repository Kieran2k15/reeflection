import { useEffect, useState, type ReactNode } from 'react'
import { Link, Navigate, NavLink, Route, Routes, useNavigate } from 'react-router'
import { getDiveConfig, getMe, signOut, type DiveConfig, type User } from './api'
import { Logo } from './shared/Logo'
import UserMenu from './shared/UserMenu'
import Summary from './summary/Summary'
import Stats from './summary/Stats'
import Trips from './trips/Trips'
import TripPage from './trips/TripPage'
import DiveList from './dives/DiveList'
import DivePage from './dives/DivePage'
import SignIn from './sign-in/SignIn'
import Footer from './shared/Footer'
import AddDive from './add-dives/AddDive'
import PhotosPage from './photos/PhotosPage'
import AboutPage from './about/AboutPage'
import PrivacyPage from './about/PrivacyPage'
import TermsPage from './about/TermsPage'
import SupportPage from './about/SupportPage'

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

  // Signed out: the sign-in page, except /about, /support, /privacy and /terms, which anyone can read
  if (user === null) {
    return (
      <>
        <Routes>
          <Route path="/about" element={<PublicPage><AboutPage /></PublicPage>} />
          <Route path="/support" element={<PublicPage><SupportPage /></PublicPage>} />
          <Route path="/privacy" element={<PublicPage><PrivacyPage /></PublicPage>} />
          <Route path="/terms" element={<PublicPage><TermsPage /></PublicPage>} />
          <Route path="*" element={<SignIn onDemo={setUser} />} />
        </Routes>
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
          <Route path="/about" element={<AboutPage />} />
          <Route path="/support" element={<SupportPage user={user} />} />
          <Route path="/privacy" element={<PrivacyPage />} />
          <Route path="/terms" element={<TermsPage />} />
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

// A page anyone can read, signed out: the logo and a way to sign in above it
function PublicPage({ children }: { children: ReactNode }) {
  return (
    <>
      <header className="topbar">
        <div className="topbar-inner">
          <Link to="/" className="brand"><Logo height={28} /></Link>
          <div className="account"><Link to="/" className="button button-small">Sign in</Link></div>
        </div>
      </header>
      <main className="page">{children}</main>
    </>
  )
}
