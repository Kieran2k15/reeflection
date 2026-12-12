import { useCallback, useState, type ReactElement } from 'react'
import { Link, useParams } from 'react-router'
import { type Trip } from '../api'
import AddDivesDialog from '../components/AddDivesDialog'
import DiveSelectionActions from '../components/DiveSelectionActions'
import DiveSiteMap, { divePosition } from '../components/DiveSiteMap'
import DiveTable from '../components/DiveTable'
import TripHeader from '../components/TripHeader'
import TripSettings from '../components/TripSettings'
import { useDiveList } from '../useDiveList'

// /trips/:id: one trip. Its name and dates, a map of all its dive sites, and its dives
export default function TripPage({ mapsKey, readOnly }: { mapsKey: string, readOnly: boolean }): ReactElement {

  const { id = '' } = useParams()

  // The trip's dives, the checked ones, and saving names typed into the table (shared with the Dives page)
  const { dives, error, selected, toggleOne, toggleAll, saveName, reload } = useDiveList(id)

  // What the header found for this trip ID (null until it has checked), and the trip: null if there's no such trip.
  // The actions and "no dives yet" help wait for it, so a trip that doesn't exist (or is another user's) never shows them
  const [checked, setChecked] = useState<{ id: string, trip: Trip | null } | null>(null)
  const trip = checked?.id === id ? checked.trip : null

  // The Add dives dialog is open
  const [adding, setAdding] = useState(false)

  // Stable for each trip ID, since TripHeader loads the trip again whenever onLoaded changes
  const handleLoaded = useCallback((loaded: Trip | null): void => setChecked({ id, trip: loaded }), [id])

  // CASE: Error loading
  if (error) {
    return <p className="error">Couldn't load this trip's dives: {error}</p>
  }

  // CASE: still loading
  if (dives === null) {
    return <p className="muted">Loading trip...</p>
  }

  // The map only shows when some of the dives have GPS
  const showMap = mapsKey !== '' && dives.some((dive) => divePosition(dive) !== null)

  return (
    <>
      <Link to="/trips" className="back">← All trips</Link>

      { /* Page header: the trip's name and dates, with the actions for checked dives, Add dives and the settings gear on the right.
           Keyed on the dive count, so the dates and count load again after dives move */ }
      <div className="page-head page-head-row">
        <TripHeader key={`${id}-${dives.length}`} tripId={id} readOnly={readOnly} onLoaded={handleLoaded} />
        {!readOnly && trip && (
          <div className="list-actions">
            <DiveSelectionActions dives={dives} selected={selected} onChanged={reload} inTrip />
            <button className="button button-small" onClick={() => setAdding(true)}>+ Add dives</button>
            <TripSettings trip={trip} />
          </div>
        )}
      </div>

      {/* Picks dives to put in this trip, then loads the trip's dives again */}
      {!readOnly && trip && (
        <AddDivesDialog
          tripId={id}
          open={adding}
          onClose={() => setAdding(false)}
          onAdded={() => {
            setAdding(false)
            reload()
          }}
        />
      )}

      {/* CASE: no dives yet */}
      {dives.length === 0 && trip && (
        <div className="empty">
          <p>No dives in this trip yet.</p>
          {!readOnly && <p>Use + Add dives to pick some, or choose this trip on a dive's page.</p>}
        </div>
      )}

      {/* Every dive site on the trip, one pin per site */}
      {showMap && (
        <section className="panel">
          <h2>Dive sites</h2>
          <DiveSiteMap dives={dives} mapsKey={mapsKey} className="dive-map-all" />
        </section>
      )}

      {dives.length > 0 && (
        <DiveTable dives={dives} selected={selected} readOnly={readOnly}
          onToggleOne={toggleOne} onToggleAll={toggleAll} onSaveName={saveName} />
      )}
    </>
  )
}
