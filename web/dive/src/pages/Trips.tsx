import { useEffect, useState, type ReactElement } from 'react'
import { getTrips, type Trip } from '../api'
import AddTripCard from '../components/AddTripCard'
import CoverPickerDialog from '../components/CoverPickerDialog'
import TripCard from '../components/TripCard'

// /trips: the user's trips as cards, newest first, with "+ Add trip" first
export default function Trips({ readOnly }: { readOnly: boolean }): ReactElement {

  // null = still loading
  const [trips, setTrips] = useState<Trip[] | null>(null)
  const [error, setError] = useState('')

  // Bumped to read the trips again, ex. after adding one
  const [version, setVersion] = useState(0)

  // The trip whose picture is being changed. null = the picker is closed
  const [editingCover, setEditingCover] = useState<Trip | null>(null)

  // The API sorts the trips, so a new trip lands in its place by date
  useEffect(() => {

    // Set by the cleanup when the trips are read again, so a slow earlier answer can't replace the newer list
    let ignore = false

    getTrips()
      .then((list) => { if (!ignore) setTrips(list) })
      .catch((err) => { if (!ignore) setError(err.message) })

    return () => { ignore = true }
  }, [version])

  // CASE: Error loading
  if (error) {
    return <p className="error">Couldn't load trips: {error}</p>
  }

  // CASE: still loading
  if (trips === null) {
    return <p className="muted">Loading trips...</p>
  }

  return (
    <>
      <div className="page-head">
        <h1>Trips</h1>
        {!readOnly && <p className="muted">Add a trip and pick its dives, or move dives into a trip from the Dives page.</p>}
      </div>

      <div className="trip-grid">
        {!readOnly && <AddTripCard onCreated={() => setVersion((current) => current + 1)} />}
        {trips.map((trip) => (
          <TripCard key={trip.id} trip={trip} onEditCover={readOnly ? undefined : () => setEditingCover(trip)} />
        ))}
      </div>

      {/* Changing a trip's picture doesn't move it, so the card updates in place */}
      {!readOnly && (
        <CoverPickerDialog
          trip={editingCover}
          onClose={() => setEditingCover(null)}
          onPicked={(tripId, cover) => {
            setTrips((current) => current?.map((listed) => listed.id === tripId ? { ...listed, cover_id: cover?.id ?? null } : listed) ?? null)
            setEditingCover(null)
          }}
        />
      )}

      {readOnly && trips.length === 0 && <p className="muted">No trips yet.</p>}
    </>
  )
}
