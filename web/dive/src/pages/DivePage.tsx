import { useEffect, useRef, useState } from 'react'
import { Link, useLocation, useParams, useSearchParams } from 'react-router'
import { getDive, listDives, updateDive, type Dive, type DiveChanges } from '../api'
import DiveProfileChart, { MetricChips, useStoredMetricsPreferences } from '../components/DiveProfileChart'
import DiveNav from '../components/DiveNav'
import DiveNotes from '../components/DiveNotes'
import PhotosPanel from '../components/PhotosPanel'
import PhotosTab from '../components/PhotosTab'
import DiveReflection from '../components/DiveReflection'
import LogbookScan from '../components/LogbookScan'
import DiveDetails from '../components/DiveDetails'
import DiveSettings from '../components/DiveSettings'
import InlineEdit from '../components/InlineEdit'
import NotFound from '../components/NotFound'
import DiveSiteMap, { divePosition } from '../components/DiveSiteMap'
import DiveStats from '../components/DiveStats'
import TripPicker from '../components/TripPicker'
import { diveEvents, diveHighlights } from '../highlights'
import { nearbyDiveWithPosition } from '../coordinates'
import { formatDiveWhen, formatSource, newestFirst } from '../format'
import { usePhotos } from '../usePhotos'

// The dive page's tabs
const TABS = [
  { name: 'overview', label: 'Overview' },
  { name: 'photos', label: 'Photos' },
  { name: 'details', label: 'Details' },
  { name: 'settings', label: 'Settings' },
] as const

// Displays /dives/:id content for a particular dive
// readOnly: allow fetch, but not generation
export default function DivePage({ mapsKey, readOnly }: { mapsKey: string, readOnly: boolean }) {

  const { id } = useParams()

  // undefined = loading, null = not found
  const [dive, setDive] = useState<Dive | null | undefined>(undefined)
  const [error, setError] = useState('')

  // Where the dive was opened from (the links on a trip's page say so), for the back link. Kept when moving
  // to older and newer dives
  const location = useLocation()
  const from = (location.state as { from?: string } | null)?.from
  const backToTrip = from?.startsWith('/trips/') ? from : null

  // Counts the name saves, so only the newest one's read-back is shown
  const latestNameSave = useRef(0)

  // Every dive, newest first: their IDs for the older and newer links, and a nearby dive's spot on the Details tab.
  // Loaded once, not for every dive
  const [allDives, setAllDives] = useState<Dive[] | null>(null)

  useEffect(() => {
    listDives()
      .then(setAllDives)
      .catch(() => setAllDives(null))
  }, [])

  // Oldest first
  const diveIds = allDives?.map((d) => d.id).reverse() ?? null

  // Which tab shows, in the address (ex. ?tab=details) so a link or reload keeps it. Overview by default,
  // and always for read-only sessions
  const [searchParams, setSearchParams] = useSearchParams()
  const tab = TABS.find(({ name }) => name === searchParams.get('tab') && !readOnly)?.name ?? 'overview'

  // Shows a tab. The page's state comes along, so "Back to trip" still knows where the dive was opened from
  function showTab(name: typeof TABS[number]['name']): void {
    setSearchParams(name === 'overview' ? {} : { tab: name }, { replace: true, state: location.state })
  }

  // Toggle display of extra data in the dive profile chart
  const [metrics, setMetrics] = useStoredMetricsPreferences([])

  // The dive's photos: a few on the Overview, all of them on the Photos tab
  const { photos, error: photosError, reload: reloadPhotos, remove: removePhoto } = usePhotos(id ? { diveId: id } : undefined)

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
    const diveId = dive.id
    const save = ++latestNameSave.current

    await updateDive(diveId, changes)
    const trimmed = (value: string | undefined, before: string | null) => (value === undefined ? before : value.trim() || null)
    setDive((d) => (d && d.id === diveId ? { ...d, site_name: trimmed(changes.site_name, d.site_name), location: trimmed(changes.location, d.location) } : d))

    // Then read it back: a cleared location falls back to the position's or the file's, which only the API knows.
    // Only the names, and only for the newest save, so a slow read-back can't undo a later change.
    // If it fails, the guess above stays until the page is reloaded
    getDive(diveId)
      .then((updated) => {
        if (!updated || save !== latestNameSave.current) return
        setDive((d) => (d && d.id === diveId ? { ...d, site_name: updated.site_name, location: updated.location } : d))
      })
      .catch(() => {})
  }

  // Shows a dive read again after a change (Details tab, re-processing). If the page has moved on to another dive
  // by the time it comes back, it's left alone
  function showUpdated(updated: Dive): void {
    setDive((d) => (d && d.id === updated.id ? updated : d))

    // Keep the list in step, and in order after a new date or time, for the arrows and "Same spot as"
    setAllDives((list) => list?.map((d) => (d.id === updated.id
      ? { ...d, position: updated.position, dive_date: updated.dive_date, dive_time: updated.dive_time }
      : d)).sort(newestFirst) ?? null)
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
        {backToTrip
          ? <Link to={backToTrip} className="back">← Back to trip</Link>
          : <Link to="/dives" className="back">← All dives</Link>}
        <DiveNav diveId={dive.id} ids={diveIds} state={location.state} />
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
            {formatDiveWhen(dive)} · {formatSource(dive.format)}
            {dive.exclude_from_stats && ' · Excluded from stats'}
          </p>

          {/* The dive's trip (or "Add to a trip"), with a pencil icon to change it. Read-only sessions just see the trip, if there is one. */}
          {(dive.trip_id || !readOnly) && (
            <div className="dive-trip muted">
              <TripPicker key={dive.id} value={dive.trip_id} readOnly={readOnly} onPick={saveTrip} />
            </div>
          )}
        </div>

      </div>

      {/* Read-only sessions just see the overview */}
      {!readOnly && (
        <div className="tabs" role="group" aria-label="Dive page">
          {TABS.map(({ name, label }) => (
            <button
              key={name}
              aria-pressed={tab === name}
              className={tab === name ? 'tab active' : 'tab'}
              onClick={() => showTab(name)}
            >
              {label}
              {/* How many photos, once there are some */}
              {name === 'photos' && photos !== null && photos.length > 0 && <span className="tab-count">{photos.length}</span>}
            </button>
          ))}
        </div>
      )}

      {/* key: a fresh tab for each dive, so an upload's summary doesn't carry over to the next dive */}
      {tab === 'photos' && (
        <PhotosTab key={dive.id} place={{ diveId: dive.id }} photos={photos} error={photosError} onUploaded={reloadPhotos} onDeleted={removePhoto} />
      )}

      {tab === 'settings' && <DiveSettings dive={dive} onChange={showUpdated} />}

      {tab === 'details' && (
        <DiveDetails dive={dive} mapsKey={mapsKey} nearby={allDives ? nearbyDiveWithPosition(dive, allDives) : null} onChange={showUpdated} />
      )}

      {tab === 'overview' && (
        <>
          {/* Dive stats summary block */}
          <DiveStats dive={dive} showSafetyStop />

          {/* The first few photos, the rest on the Photos tab */}
          <PhotosPanel photos={photos} readOnly={readOnly} addLabel="Add photos from this dive" onShowAll={() => showTab('photos')} onChanged={reloadPhotos} />

          {/* The dive chart, when there's depth data to draw (not for a dive entered by hand) */}
          {samples.length > 1 && (
            <section className="panel">
              <div className="panel-head">
                <h2>Dive profile</h2>

                {/* On/off buttons for the extra lines */}
                <MetricChips samples={samples} metrics={metrics} onChange={setMetrics} />
              </div>

              <DiveProfileChart samples={samples} highlights={diveHighlights(dive)} events={diveEvents(dive)} metrics={metrics} />
            </section>
          )}

          <div className="dive-columns">

            {/* Left: where the dive was, then notes */}
            <div className="dive-column">

              {/* GPS coordinates for the dive on the map. No heading: it's plainly a map */}
              {mapsKey && divePosition(dive) !== null && (
                <section className="panel" aria-label="Dive site">
                  <DiveSiteMap dives={[dive]} mapsKey={mapsKey} />
                  {/* Moving or removing it is on the Details tab */}
                  {!readOnly && (
                    <p className="muted">
                      <button className="link-button" onClick={() => showTab('details')}>Change or remove</button>
                    </p>
                  )}
                </section>
              )}

              {/* No position yet (no GPS fix, or entered by hand): a slim prompt to add one, on the Details tab */}
              {mapsKey && divePosition(dive) === null && !readOnly && (
                <button type="button" className="add-prompt" onClick={() => showTab('details')}>
                  {/* A map pin */}
                  <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
                    <path d="M12 21s-7-6.2-7-11.5a7 7 0 0 1 14 0C19 14.8 12 21 12 21z" />
                    <circle cx="12" cy="9.5" r="2.5" />
                  </svg>
                  Add where this dive was
                </button>
              )}

              <DiveNotes key={dive.id} notes={dive.dive_notes} readOnly={readOnly} onSave={saveNotes} />
            </div>

            {/* Right, with room to grow: the reflection (none for manual or scanned dives), or a scanned dive's logbook page */}
            <div className="dive-column">
              {dive.format !== 'manual' && dive.format !== 'logbook' && <DiveReflection diveId={dive.id} readOnly={readOnly} />}
              {dive.format === 'logbook' && <LogbookScan key={`scan-${dive.id}`} diveId={dive.id} />}
            </div>
          </div>
        </>
      )}
    </>
  )
}
