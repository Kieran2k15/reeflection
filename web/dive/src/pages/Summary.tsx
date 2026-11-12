import { useEffect, useState } from 'react'
import { Link } from 'react-router'
import { listDives, type Dive, type User } from '../api'
import LatestDivePanel from '../components/LatestDivePanel'
import DiveSiteMap from '../components/DiveSiteMap'
import { formatDate, formatDepth, formatDuration, formatHours, formatTemp, firstName } from '../format'

// 20 min dive threshold constant
const COUNTED_DIVE_SECONDS = 20 * 60

// Recent dive list cap
const RECENT_COUNT = 10

export default function Summary({ user, mapsKey }: { user: User; mapsKey: string }) {

  // List of dives. null = loading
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

  // Compute some global dive stats based on the list of loaded dives.
  const totalSeconds = dives.reduce((sum, d) => sum + d.duration_seconds, 0)
  const countedDives = dives.filter((d) => d.duration_seconds > COUNTED_DIVE_SECONDS).length
  const deepest = dives.reduce((best, d) => (d.max_depth_m > best.max_depth_m ? d : best))
  const longest = dives.reduce((best, d) => (d.duration_seconds > best.duration_seconds ? d : best))

  // Filter out dives that don't have temp recorded, since it's optional
  const withTemp = dives.filter((d) => d.min_temp_c != null)
  const coldest = withTemp.length > 0 ? withTemp.reduce((best, d) => (d.min_temp_c! < best.min_temp_c! ? d : best)) : null

  return (
    <>
      {/* Page header*/}
      <div className="page-head">
        <h1>Welcome back, {firstName(user.name)}</h1>
      </div>

      {/* Global dive stats */}
      <dl className="stats stats-totals">
        <div>
          <dt>dives</dt>
          <dd>{dives.length}</dd>
        </div>
        <div>
          <dt>total time underwater</dt>
          <dd>{formatHours(totalSeconds)}</dd>
        </div>
        <div>
          <dt>dives longer than 20 minutes</dt>
          <dd>{countedDives}</dd>
        </div>
        <div className="record">
          <dt>deepest dive</dt>
          <dd><Link to={`/dives/${deepest.id}`}>{formatDepth(deepest.max_depth_m)}</Link></dd>
        </div>
        <div className="record">
          <dt>longest dive</dt>
          <dd><Link to={`/dives/${longest.id}`}>{formatDuration(longest.duration_seconds)}</Link></dd>
        </div>
        <div className="record">
          <dt>coldest dive</dt>
          <dd>
            {coldest
              ? <Link to={`/dives/${coldest.id}`}>{formatTemp(coldest.min_temp_c)}</Link>
              : 'Unknown'}
          </dd>
        </div>
      </dl>

      {/* Map of all dive sites. Hidden when no dives have GPS (e.g. Shearwater only) */}
      {mapsKey && dives.some((d) => d.latitude !== null && d.longitude !== null) && (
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
