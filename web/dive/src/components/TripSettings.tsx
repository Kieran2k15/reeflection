import { useRef, useState, type ReactElement } from 'react'
import { useNavigate } from 'react-router'
import { deleteTrip, type Trip } from '../api'
import { useDismiss } from '../useDismiss'
import ConfirmDialog from './ConfirmDialog'
import { GearIcon } from './DiveSettings'

// Settings for one trip: a gear button on the trip's page, with a dropdown under it.
// Delete trip asks to confirm, deletes it, then goes back to the Trips page
export default function TripSettings({ trip }: { trip: Trip }): ReactElement {

  const [open, setOpen] = useState(false)

  // Delete trip: the confirmation dialog, whether the delete is running, and what went wrong
  const [confirming, setConfirming] = useState(false)
  const [deleting, setDeleting] = useState(false)
  const [error, setError] = useState('')

  const navigate = useNavigate()

  // The dropdown and its button, to tell clicks inside it from clicks elsewhere
  const menuRef = useRef<HTMLDivElement>(null)
  useDismiss(menuRef, open, () => setOpen(false))

  // Confirmed in the dialog: delete, then back to the Trips page
  async function confirmDelete(): Promise<void> {

    setDeleting(true)
    setError('')

    try {
      await deleteTrip(trip.id)
      navigate('/trips')
    } catch (err) {
      setError(`Couldn't delete the trip: ${(err as Error).message}`)
      setDeleting(false)
      setConfirming(false)
    }
  }

  return (
    <>
      {error && <span className="error">{error}</span>}

      <div className="dive-settings" ref={menuRef}>

        <button
          className="icon-button"
          onClick={() => setOpen(!open)}
          aria-expanded={open}
          aria-haspopup="menu"
          aria-label="Trip settings"
          title="Trip settings"
        >
          <GearIcon />
        </button>

        {open && (
          <div className="menu" role="menu">

            {/* Closes the menu, then asks to confirm */}
            <button
              className="menu-item menu-item-danger"
              role="menuitem"
              onClick={() => {
                setOpen(false)
                setConfirming(true)
              }}
            >
              Delete trip
            </button>
          </div>
        )}
      </div>

      <ConfirmDialog
        open={confirming}
        title={`Delete ${trip.name}?`}
        confirmLabel="Delete"
        danger
        busy={deleting}
        onConfirm={confirmDelete}
        onCancel={() => setConfirming(false)}
      >
        <p className="muted">This will remove the trip permanently. Are you sure?</p>
      </ConfirmDialog>
    </>
  )
}
