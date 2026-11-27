import { useEffect, useState } from 'react'
import { Link } from 'react-router'
import { getLatestDive, type Dive } from '../api'
import DiveProfileChart, { MetricChips, useStoredMetricsPreferences } from './DiveProfileChart'
import DiveStats from './DiveStats'
import { diveEvents, diveHighlights } from '../highlights'
import { formatDate, formatSource, formatTime } from '../format'

// Latest dive panel, used on summary page and dive list page
export default function LatestDivePanel() {

  // The latest dive. API returns samples
  // undefined = loading, null = no dives
  const [dive, setDive] = useState<Dive | null | undefined>(undefined)
  const [error, setError] = useState('')

  // Extra lines drawn on the chart.
  const [metrics, setMetricsPreferences] = useStoredMetricsPreferences([])

  useEffect(() => {

    let ignore = false

    getLatestDive()
      .then((d) => { if (!ignore) setDive(d) })
      .catch((err) => { if (!ignore) setError(err.message) })

    return () => { ignore = true }
  }, [])

  // CASE: Failed to fetch
  if (error) {
    return <p className="error">Couldn't load your latest dive: {error}</p>
  }

  // CASE: Still loading. An empty panel, so the page doesn't jump when it fills in
  if (dive === undefined) {
    return <section className="panel"><p className="muted">Loading latest dive...</p></section>
  }

  // CASE: No dives. The page shows its own "No dives yet", so nothing here
  if (dive === null) {
    return null
  }

  const samples = dive.samples ?? []

  return (

    <section className="panel latest-dive-panel">
      <div className="panel-head">
        <div>

          {/* Header */}
          <h2>Latest dive</h2>

          {/* Subtitle for this particular dive. TODO: Use GPS coordinates if available to get position or dive site */}
          <p className="muted">
            {formatDate(dive.start_time_local)} · {formatTime(dive.start_time_local)} · {formatSource(dive.format)}
          </p>
        </div>

        {/* Link to dig into dive details */}
        <Link to={`/dives/${dive.id}`}>Open dive</Link>
      </div>

      {/* Stats for the dive (depth, temp etc) */}
      <DiveStats dive={dive} />

      {/* On/off buttons for extra dive data. Won't appear if there is no data */}
      <MetricChips samples={samples} metrics={metrics} onChange={setMetricsPreferences} />

      {/* Dive profile chart if the dive contains samples*/}
      {samples.length > 1 ? <DiveProfileChart samples={samples} highlights={diveHighlights(dive)} events={diveEvents(dive)} metrics={metrics} /> : <p className="muted">This dive log has no depth data recorded.</p>}
    </section>
  )
}
