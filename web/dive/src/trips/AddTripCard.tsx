import { useState, type ReactElement } from 'react'
import { type Trip } from '../api'
import NewTripDialog from './NewTripDialog'

// The "+ Add trip" card at the start of the Trips page, like a new album.
// Opens a dialog to name the trip and pick its dives
export default function AddTripCard({ onCreated }: { onCreated: (trip: Trip) => void }): ReactElement {

  const [open, setOpen] = useState(false)

  return (
    <>
      <button className="panel trip-card trip-add" onClick={() => setOpen(true)}>
        + Add trip
      </button>

      <NewTripDialog
        open={open}
        onClose={() => setOpen(false)}
        onCreated={(trip) => {
          setOpen(false)
          onCreated(trip)
        }}
      />
    </>
  )
}
