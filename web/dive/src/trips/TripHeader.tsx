import { useEffect, useRef, useState, type ReactElement } from 'react'
import { getTrip, renameTrip, type Trip } from '../api'
import { formatDateRange } from '../shared/format'
import InlineEdit from '../shared/InlineEdit'
import NotFound from '../shared/NotFound'

// The top of a trip's page (/trips/:id): the trip's name (editable),
// and its dates and number of dives.
// onLoaded: gets the trip once loaded, and again after a rename. null if there's no such trip (so the page can drop its "no dives yet" help)
export default function TripHeader({ tripId, readOnly, onLoaded }: {
  tripId: string
  readOnly: boolean
  onLoaded?: (trip: Trip | null) => void
}): ReactElement {

  // undefined = loading, null = not found
  const [trip, setTrip] = useState<Trip | null | undefined>(undefined)
  const [error, setError] = useState('')

  useEffect(() => {

    // Set by the cleanup when the header goes (ex. another trip), so a slow answer can't report the old trip to the page
    let ignore = false

    getTrip(tripId)
      .then((found) => {
        if (ignore) return
        setTrip(found)
        onLoaded?.(found)
      })
      .catch((err) => { if (!ignore) setError(err.message) })

    return () => { ignore = true }
  }, [tripId, onLoaded])

  // Whether the header is still showing, so a rename that finishes after it's gone (ex. another trip) doesn't report back
  const showing = useRef(true)
  useEffect(() => {
    showing.current = true
    return () => { showing.current = false }
  }, [])

  // Saves a new name, then shows it. An empty name is refused by the API, and InlineEdit shows that
  async function saveName(name: string): Promise<void> {
    if (!trip) return
    await renameTrip(trip.id, name)
    if (!showing.current) return
    const renamed = { ...trip, name: name.trim() }
    setTrip(renamed)
    onLoaded?.(renamed)
  }

  // CASE: loading
  if (trip === undefined && !error) {
    return <div className="page-head"><h1>Trip</h1></div>
  }

  // CASE: couldn't load it, ex. the API is down
  if (trip === undefined) {
    return (
      <div className="page-head">
        <h1>Trip</h1>
        <p className="error">Couldn't load this trip: {error}</p>
      </div>
    )
  }

  // CASE: no such trip, or it's another user's
  if (trip === null) {
    return <NotFound title="Trip not found" message="It may have been deleted, or the link is wrong." to="/trips" linkLabel="Go to your trips" />
  }

  return (
    <div className="page-head">
      <h1>
        <InlineEdit value={trip.name} label="Rename trip" placeholder="ex. Raja Ampat" readOnly={readOnly} onSave={saveName}>
          {trip.name}
        </InlineEdit>
      </h1>
      <p className="muted">
        {trip.first_dive && trip.last_dive && <>{formatDateRange(trip.first_dive, trip.last_dive)} · </>}
        {trip.dive_count} {trip.dive_count === 1 ? 'dive' : 'dives'}
      </p>
    </div>
  )
}
