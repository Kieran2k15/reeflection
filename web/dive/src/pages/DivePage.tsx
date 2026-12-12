import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router'
import { getDive, listDives, updateDive, type Dive, type DiveChanges } from '../api'
import DiveProfileChart, { MetricChips, useStoredMetricsPreferences } from '../components/DiveProfileChart'
import DiveNav from '../components/DiveNav'
import DiveNotes from '../components/DiveNotes'
import DiveReflection from '../components/DiveReflection'
import DiveSettings from '../components/DiveSettings'
import InlineEdit from '../components/InlineEdit'
import NotFound from '../components/NotFound'
import DiveSiteMap, { divePosition } from '../components/DiveSiteMap'
import DiveStats from '../components/DiveStats'
import TripPicker from '../components/TripPicker'
import { diveEvents, diveHighlights } from '../highlights'
import { formatDate, formatSource, formatTime } from '../format'

// Displays /dives/:id content for a particular dive
// readOnly: allow fetch, but not generation
export default function DivePage({ mapsKey, readOnly }: { mapsKey: string, readOnly: boolean }) {

  const { id } = useParams()

  // undefined = loading, null = not found
  const [dive, setDive] = useState<Dive | null | undefined>(undefined)
  const [error, setError] = useState('')

  // Every dive's ID, oldest first, for the older and newer links. Loaded once, not for every dive
  const [diveIds, setDiveIds] = useState<string[] | null>(null)

  useEffect(() => {
    listDives()
      .then((dives) => setDiveIds(dives.map((d) => d.id).reverse()))
      .catch(() => setDiveIds(null))
  }, [])

  // Toggle display of extra data in the dive profile chart
  const [metrics, setMetrics] = useStoredMetricsPreferences([])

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
    return <NotFound title="Dive not found" message="It may have been deleted, or the link is wrong." to="/dives" linkLabel="Go to your dives" />
  }

  const samples = dive.samples ?? []

  // Saves a site name or location typed into the header, then shows it
  async function saveName(changes: DiveChanges) {
    if (!dive) return
    await updateDive(dive.id, changes)
    const trimmed = (value: string | undefined, before: string | null) => (value === undefined ? before : value.trim() || null)
    setDive({ ...dive, site_name: trimmed(changes.site_name, dive.site_name), location: trimmed(changes.location, dive.location) })
  }

  // Moves the dive to another trip ("" for no trip), then shows it
  async function saveTrip(tripId: string): Promise<void> {
    if (!dive) return
    const diveId = dive.id
    await updateDive(diveId, { trip_id: tripId })
    setDive((d) => (d && d.id === diveId ? { ...d, trip_id: tripId || null } : d))
  }

  async function saveNotes(notes: string) {
    if (!dive) return
    const diveId = dive.id
    await updateDive(diveId, { dive_notes: notes })

    // Notes saved on the way to another dive belong to the old one, not the one showing now
    setDive((d) => (d && d.id === diveId ? { ...d, dive_notes: notes.trim() || null } : d))
  }

  return (
    <>
      {/* Back to the list, with older and newer dives on the right */}
      <div className="dive-page-nav">
        <Link to="/dives" className="back">← All dives</Link>
        <DiveNav diveId={dive.id} ids={diveIds} />
      </div>

      {/* Page header, date + dive's settings */}
      <div className="page-head page-head-row">
        <div className="page-head">
          {/* Dive location and site info, user editable */}
          <h1>
            <InlineEdit value={dive.location} label="Edit location" placeholder="ex. Cozumel, Mexico"
              readOnly={readOnly} onSave={(value) => saveName({ location: value })}>
              {dive.location ?? <span className="unnamed">Unknown location</span>}
            </InlineEdit>
          </h1>
          <p className="muted">
            {(dive.site_name || !readOnly) && (
              <>
                <InlineEdit value={dive.site_name} label={dive.site_name ? 'Edit site' : 'Name this site'} placeholder="ex. Palancar Reef"
                  readOnly={readOnly} onSave={(value) => saveName({ site_name: value })}>
                  {dive.site_name ?? <span className="unnamed">Add site name</span>}
                </InlineEdit>
                {' · '}
              </>
            )}
            {formatDate(dive.start_time_local)} · {formatTime(dive.start_time_local)} · {formatSource(dive.format)}
            {dive.exclude_from_stats && ' · Excluded from stats'}
          </p>

          {/* The dive's trip (or "Add to a trip"), with a pencil icon to change it. Read-only sessions just see the trip, if there is one. */}
          {(dive.trip_id || !readOnly) && (
            <div className="dive-trip muted">
              <TripPicker key={dive.id} value={dive.trip_id} readOnly={readOnly} onPick={saveTrip} />
            </div>
          )}
        </div>

        {/* Read-only sessions can't change settings */}
        {!readOnly && <DiveSettings dive={dive} onChange={setDive} />}
      </div>

      {/* Dive stats summary block */}
      <DiveStats dive={dive} showSafetyStop />

      {/* The dive chart */}
      <section className="panel">
        <div className="panel-head">
          <h2>Dive profile</h2>

          {/* On/off buttons for the extra lines */}
          <MetricChips samples={samples} metrics={metrics} onChange={setMetrics} />
        </div>

        {/* Only show if there us sample data */}
        {samples.length > 1 ? <DiveProfileChart samples={samples} highlights={diveHighlights(dive)} events={diveEvents(dive)} metrics={metrics} /> : <p className="muted">This log has no samples recorded.</p>}
      </section>

      <div className="dive-columns">

        {/* Reflection, with notes under it */}
        <div className="dive-column">
          <DiveReflection diveId={dive.id} readOnly={readOnly} />
          <DiveNotes key={dive.id} notes={dive.dive_notes} readOnly={readOnly} onSave={saveNotes} />
        </div>

        {/* GPS coordinates for the dive on the map */}
        {mapsKey && divePosition(dive) !== null && (
          <section className="panel">
            <h2>Dive site</h2>
            <DiveSiteMap dives={[dive]} mapsKey={mapsKey} />
          </section>
        )}
      </div>
    </>
  )
}
