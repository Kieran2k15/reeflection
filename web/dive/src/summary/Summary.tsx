import { useEffect, useState } from 'react'
import { Link } from 'react-router'
import { getSummary, listDives, type Dive, type MonthCount, type User } from '../api'
import LatestDivePanel from './LatestDivePanel'
import LatestPhotosPanel from './LatestPhotosPanel'
import DiveSiteMap, { divePosition } from '../dive-site/DiveSiteMap'
import DivesByMonthChart from './DivesByMonthChart'
import RecentTrips from '../trips/RecentTrips'
import { formatDate, formatDepth, formatDuration, firstName } from '../shared/format'

// Recent dive list cap
const RECENT_COUNT = 10

export default function Summary({ user, mapsKey }: { user: User; mapsKey: string }) {

  // List of dives, for the map and recent dives. null = loading
  const [dives, setDives] = useState<Dive[] | null>(null)

  // Dives per month for the chart, from the summary. null = loading
  const [months, setMonths] = useState<MonthCount[] | null>(null)

  const [error, setError] = useState('')

  useEffect(() => {

    setError('')

    // Set by the cleanup below when the page closes, so a slow answer doesn't update a page that's gone
    let ignore = false

    listDives()
      .then((list) => { if (!ignore) setDives(list) })
      .catch((err) => { if (!ignore) setError(err.message) })

    // The chart is extra, so if the summary fails the chart is left out rather than the whole page
    getSummary()
      .then((summary) => { if (!ignore) setMonths(summary.dives_by_month) })
      .catch(() => { if (!ignore) setMonths([]) })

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
        {!user.read_only && <Link className="button" to="/add">Upload dives</Link>}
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
          {/* The standard map's height (shorter than a trip's), so the photos and latest dive under it stay in view */}
          <DiveSiteMap dives={dives} mapsKey={mapsKey} />
        </section>
      )}

      <div className="summary-row">

        {/* Left-hand column: the latest photos (hidden with none), then the latest dive */}
        <div className="summary-main">
          <LatestPhotosPanel readOnly={user.read_only ?? false} />
          <LatestDivePanel />
        </div>

        {/* Right-hand column: dives per month, recent trips, then recent dives */}
        <div className="summary-side">

          {/* Dives per month, last 12 months */}
          {months && months.length > 0 && (
            <section className="panel">
              <div className="panel-head">
                <h2>Dives per month</h2>
              </div>
              <DivesByMonthChart months={months} />
            </section>
          )}

          {/* Recent trips, loaded by the panel itself. Hidden when there are none */}
          <RecentTrips />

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
                    <td><Link to={`/dives/${d.id}`}>{formatDate(d.dive_date)}</Link></td>
                    <td className="num">{formatDepth(d.max_depth_m)}</td>
                    <td className="num">{formatDuration(d.duration_seconds)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </section>

        </div>

      </div>
    </>
  )
}
