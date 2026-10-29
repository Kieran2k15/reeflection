import { useEffect, useState } from 'react'
import { Link } from 'react-router'
import { listDives, type Dive } from '../api'
import { formatDate, formatDepth, formatDuration, formatSource, formatTemp, formatTime } from '../format'

// Home page: every dive in a table, newest first
export default function DiveList() {

  // Array of Dive type, stores retrieved dives
  // null = still loading
  const [dives, setDives] = useState<Dive[] | null>(null)

  const [error, setError] = useState('')

  useEffect(() => {
    listDives()
      .then(setDives)
      .catch((err) => setError(err.message))
  }, [])

  // CASE: Error loading
  if (error) {
    return <p className="error">Couldn't load dives: {error}</p>
  }

  // CASE: Loading dives, dives not set yet
  if (dives === null) {
    return <p className="muted">Loading dives...</p>
  }

  // CASE: Loaded but no dives available
  if (dives.length === 0) {
    return (
      <div className="empty">
        <p>No dives yet</p>
        <Link className="button" to="/upload">Upload a dive log</Link>
      </div>
    )
  }

  return (
    <>
      <div className="page-head">
        <h1>Dives</h1>
      </div>

      {/* Dive Table */}
      <div className="table-wrap">
        <table className="table">
          <thead>
            <tr>
              {/* Dive column headers */}
              <th>Date</th>
              <th>Time</th>
              <th className="num">Max depth</th>
              <th className="num">Duration</th>
              <th className="num">Min temp</th>
              <th>Computer</th>
            </tr>
          </thead>
          <tbody>
            {/* Dive content rows */}
            {dives.map((d) => (
              <tr key={d.id}>
                {/* Link to individual dive page */}
                <td>
                  <Link to={`/dives/${d.id}`}>{formatDate(d.start_time)}</Link>
                </td>
                <td>{formatTime(d.start_time)}</td>
                <td className="num">{formatDepth(d.max_depth_m)}</td>
                <td className="num">{formatDuration(d.duration_seconds)}</td>
                <td className="num">{formatTemp(d.min_temp_c)}</td>
                <td className="muted">{formatSource(d.format)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </>
  )
}
