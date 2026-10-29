import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router'
import { getDive, type Dive } from '../api'
import DiveProfileChart from '../components/DiveProfileChart'
import { formatDate, formatDepth, formatDuration, formatSource, formatTemp, formatTime } from '../format'

// Displays /dives/:id content for a particular dive
export default function DivePage() {

  const { id } = useParams()

  // undefined = loading, null = not found
  const [dive, setDive] = useState<Dive | null | undefined>(undefined)
  const [error, setError] = useState('')

  // Update page if dive ID changes
  useEffect(() => {
    if (!id) return

    // Start fresh: don't keep showing the previous dive, or its error, while this one loads
    setDive(undefined)
    setError('')

    // Set by the cleanup below when the id changes again (or the page closes).
    // Stops a slow answer for an old dive from overwriting the newer one
    let ignore = false

    getDive(id)
      .then((d) => { if (!ignore) setDive(d) })
      .catch((err) => { if (!ignore) setError(err.message) })

    return () => { ignore = true }
  }, [id])

  // CASE: Failed to fetch the dive
  if (error) {
    return <p className="error">Couldn't load this dive: {error}</p>
  }

  // CASE: dive hasn't been set yet, so it's still loading
  if (dive === undefined) {
    return <p className="muted">Loading dive...</p>
  }

  // CASE: dive doesn't exist, error.
  // Can test with path http://localhost:5173/dives/im-not-a-dive-id
  if (dive === null) {
    return (
      <div className="empty">
        <p>Dive not found.</p>
        <Link to="/dives">Back to your dives</Link>
      </div>
    )
  }

  const samples = dive.samples ?? []

  // Average depth for this dive (sum of depths / number of samples)
  const avgDepth = samples.length > 0
    ? samples.reduce((sum, s) => sum + s.depth_m, 0) / samples.length
    : null

  return (
    <>
      {/* Link to return to main page */}
      <Link to="/dives" className="back">← All dives</Link>

      {/* Page header, just the date for now. */}
      <div className="page-head">
        <h1>{formatDate(dive.start_time)}</h1>
        <p className="muted">
          {formatTime(dive.start_time)} · {formatSource(dive.format)} · {dive.filename}
        </p>
      </div>

      {/* Dive stats summary */}
      <dl className="stats">
        <div>
          <dt>Max depth</dt>
          <dd>{formatDepth(dive.max_depth_m)}</dd>
        </div>
        <div>
          <dt>Average depth</dt>
          <dd>{avgDepth === null ? 'Unknown' : formatDepth(avgDepth)}</dd>
        </div>
        <div>
          <dt>Duration</dt>
          <dd>{formatDuration(dive.duration_seconds)}</dd>
        </div>
        <div>
          <dt>Min temp</dt>
          <dd>{formatTemp(dive.min_temp_c)}</dd>
        </div>
      </dl>

      {/* The dive chart */}
      <section className="panel">
        <h2>Dive profile</h2>
        {samples.length > 1
          ? <DiveProfileChart samples={samples} />
          : <p className="muted">This log has no samples recorded.</p>}
      </section>
    </>
  )
}
