import { useEffect, useState } from 'react'
import { Link } from 'react-router'
import { listDives, type Dive, type User } from '../api'
import LatestDivePanel from '../components/LatestDivePanel'
import DiveSiteMap, { divePosition } from '../components/DiveSiteMap'
import { formatDate, formatDepth, formatDuration, firstName } from '../format'

// Recent dive list cap
const RECENT_COUNT = 10

export default function Summary({ user, mapsKey }: { user: User; mapsKey: string }) {

  // List of dives, for the map and recent dives. null = loading
  const [dives, setDives] = useState<Dive[] | null>(null)

  const [error, setError] = useState('')

  useEffect(() => {

    setError('')

    // Set by the cleanup below when the page closes, so a slow answer doesn't update a page that's gone
    let ignore = false

    listDives()
      .then((list) => { if (!ignore) setDives(list) })
      .catch((err) => { if (!ignore) setError(err.message) })

    return () => { ignore = true }
  }, [])

  // CASE: Failed to fetch
  if (error) {
    return <p className="error">Couldn't load your summary: {error}</p>
  }

  // CASE: Still loading
  if (dives === null) {
    return <p className="muted">Loading...</p>
  }

  // CASE: No dives yet
  if (dives.length === 0) {
    return (
      <div className="empty">
        <p>No dives yet</p>
        {!user.read_only && <Link className="button" to="/upload">Upload a dive log</Link>}
      </div>
    )
  }

  return (
    <>
      {/* Page header*/}
      <div className="page-head">
        <h1>Welcome back, {firstName(user.name)}</h1>
      </div>

      {/* Map of all dive sites. Hidden when no dives have GPS (ex. Shearwater only) */}
      {mapsKey && dives.some((d) => divePosition(d) !== null) && (
        <section className="panel">
          <div className="panel-head">
            <h2>Dive sites</h2>
          </div>
          <DiveSiteMap dives={dives} mapsKey={mapsKey} className="dive-map-all" />
        </section>
      )}

      <div className="summary-row">

        {/* The latest dive */}
        <LatestDivePanel />

        {/* List of recent dives*/}
        <section className="panel">
          <div className="panel-head">
            <h2>Recent dives</h2>
            <Link to="/dives">All {dives.length}</Link>
          </div>

          <table className="table table-compact">
            <tbody>
              {dives.slice(0, RECENT_COUNT).map((d) => (
                <tr key={d.id}>
                  {/* Link for dive details */}
                  <td><Link to={`/dives/${d.id}`}>{formatDate(d.start_time_local)}</Link></td>
                  <td className="num">{formatDepth(d.max_depth_m)}</td>
                  <td className="num">{formatDuration(d.duration_seconds)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </section>

      </div>
    </>
  )
}
