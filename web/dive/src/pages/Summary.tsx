import { useEffect, useState } from 'react'
import { Link } from 'react-router'
import { getSummary, listDives, type Dive, type DiveRecord, type DiveSummary, type User } from '../api'
import LatestDivePanel from '../components/LatestDivePanel'
import DiveSiteMap, { divePosition } from '../components/DiveSiteMap'
import { formatDate, formatDepth, formatDuration, formatHours, formatTemp, firstName } from '../format'

// Recent dive list cap
const RECENT_COUNT = 10

export default function Summary({ user, mapsKey }: { user: User; mapsKey: string }) {

  // List of dives, for the map and recent dives. null = loading
  const [dives, setDives] = useState<Dive[] | null>(null)

  // Totals and records, worked out by the API. null = loading
  const [summary, setSummary] = useState<DiveSummary | null>(null)

  const [error, setError] = useState('')

  useEffect(() => {

    setError('')

    // Set by the cleanup below when the page closes, so a slow answer doesn't update a page that's gone
    let ignore = false

    // Both at once
    Promise.all([listDives(), getSummary()])
      .then(([list, totals]) => {
        if (!ignore) {
          setDives(list)
          setSummary(totals)
        }
      })
      .catch((err) => { if (!ignore) setError(err.message) })

    return () => { ignore = true }
  }, [])

  // CASE: Failed to fetch
  if (error) {
    return <p className="error">Couldn't load your summary: {error}</p>
  }

  // CASE: Still loading
  if (dives === null || summary === null) {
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

      {/* Global dive stats: totals on the first row, depth and records on the second */}
      <dl className="stats stats-totals">
        <div>
          <dt>dives</dt>
          <dd>{summary.total_dives}</dd>
        </div>
        <div>
          <dt>dives in the last 12 months</dt>
          <dd>{summary.total_year_dives}</dd>
        </div>
        <div>
          <dt>total time underwater</dt>
          <dd>{formatHours(summary.total_seconds)}</dd>
        </div>
        <div>
          <dt>dives longer than 20 minutes</dt>
          <dd>{summary.total_counted_dives}</dd>
        </div>
        <div>
          <dt>dives to 30 m or deeper</dt>
          <dd>{summary.deep_dives_count}</dd>
        </div>
        <RecordStat label="deepest dive" record={summary.deepest} text={formatDepth} />
        <RecordStat label="longest dive" record={summary.longest} text={formatDuration} />

        {/* Coldest and warmest together, blue and red. Warmest is by each dive's coldest reading, which the sun can't heat up.
            Both are there or neither is (no dive has a temperature) */}
        <div className="record">
          <dt>coldest and warmest dives</dt>
          <dd>
            {summary.coldest && summary.warmest
              ? <>
                  <Link className="temp-cold" to={`/dives/${summary.coldest.dive_id}`}>{formatTemp(summary.coldest.value)}</Link>
                  {' to '}
                  <Link className="temp-warm" to={`/dives/${summary.warmest.dive_id}`}>{formatTemp(summary.warmest.value)}</Link>
                </>
              : 'Unknown'}
          </dd>
        </div>
      </dl>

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

// One record in the stats (ex. deepest dive): its value, linking to the dive that holds it.
// "Unknown" when no dive qualifies
function RecordStat({ label, record, text }: {
  label: string
  record: DiveRecord | null
  text: (value: number) => string
}) {
  return (
    <div className="record">
      <dt>{label}</dt>
      <dd>{record ? <Link to={`/dives/${record.dive_id}`}>{text(record.value)}</Link> : 'Unknown'}</dd>
    </div>
  )
}
