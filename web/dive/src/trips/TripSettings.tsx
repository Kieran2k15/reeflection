import { useState, type ReactElement } from 'react'
import { useNavigate } from 'react-router'
import { deleteTrip, type Trip } from '../api'
import ConfirmDialog from '../shared/ConfirmDialog'

// The trip page's Settings tab, like a dive's: delete the trip. It asks to confirm, deletes it, then goes back to the
// Trips page
export default function TripSettings({ trip }: { trip: Trip }): ReactElement {

  // Delete trip: the confirmation dialog, whether the delete is running, and what went wrong
  const [confirming, setConfirming] = useState(false)
  const [deleting, setDeleting] = useState(false)
  const [error, setError] = useState('')

  const navigate = useNavigate()

  // Confirmed in the dialog: delete, then the Trips page (replacing this one, so Back doesn't return to it)
  async function confirmDelete(): Promise<void> {

    setDeleting(true)
    setError('')

    try {
      await deleteTrip(trip.id)
      navigate('/trips', { replace: true })
    } catch (err) {
      setError(`Couldn't delete the trip: ${(err as Error).message}`)
      setDeleting(false)
      setConfirming(false)
    }
  }

  return (
    <section className="panel dive-settings-tab">

      <div className="dive-settings-buttons">
        {/* Asks to confirm first */}
        <button className="button button-danger button-small" onClick={() => setConfirming(true)}>
          Delete trip
        </button>
      </div>

      {error && <p className="error" role="alert">{error}</p>}

      <ConfirmDialog
        open={confirming}
        title={`Delete ${trip.name}?`}
        confirmLabel="Delete"
        danger
        busy={deleting}
        onConfirm={confirmDelete}
        onCancel={() => setConfirming(false)}
      >
        <p className="muted">The trip is removed. Its dives and photos stay, just not in a trip.</p>
      </ConfirmDialog>
    </section>
  )
}
