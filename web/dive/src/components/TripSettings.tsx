import { useRef, useState, type ReactElement } from 'react'
import { useNavigate } from 'react-router'
import { deleteTrip, type Trip } from '../api'
import { useDismiss } from '../useDismiss'
import ConfirmDialog from './ConfirmDialog'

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

// Gear outline, from Lucide's settings icon (ISC licence)
function GearIcon(): ReactElement {
  return (
    <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <path d="M12.22 2h-.44a2 2 0 0 0-2 2v.18a2 2 0 0 1-1 1.73l-.43.25a2 2 0 0 1-2 0l-.15-.08a2 2 0 0 0-2.73.73l-.22.38a2 2 0 0 0 .73 2.73l.15.1a2 2 0 0 1 1 1.72v.51a2 2 0 0 1-1 1.74l-.15.09a2 2 0 0 0-.73 2.73l.22.38a2 2 0 0 0 2.73.73l.15-.08a2 2 0 0 1 2 0l.43.25a2 2 0 0 1 1 1.73V20a2 2 0 0 0 2 2h.44a2 2 0 0 0 2-2v-.18a2 2 0 0 1 1-1.73l.43-.25a2 2 0 0 1 2 0l.15.08a2 2 0 0 0 2.73-.73l.22-.39a2 2 0 0 0-.73-2.73l-.15-.08a2 2 0 0 1-1-1.74v-.5a2 2 0 0 1 1-1.74l.15-.09a2 2 0 0 0 .73-2.73l-.22-.38a2 2 0 0 0-2.73-.73l-.15.08a2 2 0 0 1-2 0l-.43-.25a2 2 0 0 1-1-1.73V4a2 2 0 0 0-2-2z" />
      <circle cx="12" cy="12" r="3" />
    </svg>
  )
}
