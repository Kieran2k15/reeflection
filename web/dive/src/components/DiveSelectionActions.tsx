import { useState, type ReactElement } from 'react'
import { batchUpdateDives, deleteDives, type Dive } from '../api'
import { formatDate, formatDepth, formatTime } from '../format'
import ConfirmDialog from './ConfirmDialog'
import TripPicker from './TripPicker'

// What you can do with the checked dives, next to the page's heading: Add to trip and Delete (with a confirmation),
// or on a trip's page, Move to trip and Remove from trip.
// Only shows when at least one dive is checked.
// onChanged: the page loads its dives again afterwards
// inTrip: on a trip's page, Remove from trip instead of Delete, so deleting isn't mistaken for taking dives out of the trip
export default function DiveSelectionActions({ dives, selected, onChanged, inTrip = false }: {
  dives: Dive[]
  selected: Set<string>
  onChanged: () => Promise<void>
  inTrip?: boolean
}): ReactElement | null {

  // What went wrong removing or deleting, shown next to the buttons
  const [error, setError] = useState('')

  // A move or Remove from trip is running. Only one at a time, or a slower Remove could undo a move of the same dives
  const [moving, setMoving] = useState(false)
  const [removing, setRemoving] = useState(false)

  // The dive(s) waiting for delete confirmation (null = dialog closed), and whether the delete is running
  // Every checked dive, from the Delete button next to the heading
  const [toDelete, setToDelete] = useState<Dive[] | null>(null)
  const [deleting, setDeleting] = useState(false)

  // "Add to trip" on the checked dives ("" for no trip). The page loads the list again afterwards:
  // on a trip's page, dives moved somewhere else leave the list
  async function moveSelected(toTripId: string): Promise<void> {
    setMoving(true)
    try {
      await batchUpdateDives([...selected], { trip_id: toTripId })
      await onChanged()
    } finally {
      setMoving(false)
    }
  }

  // "Remove from trip" on a trip's page: takes the checked dives out of it, keeping the dives
  async function removeSelected(): Promise<void> {

    setRemoving(true)
    setError('')

    try {
      await moveSelected('')
    } catch (err) {
      setError(`Couldn't remove: ${(err as Error).message}`)
    } finally {
      setRemoving(false)
    }
  }

  // Confirmed in the dialog: delete, then load the list again once the API has deleted the dive(s)
  async function confirmDelete(): Promise<void> {

    if (!toDelete) return

    // Temporary state while call is being made
    setDeleting(true)

    setError('')

    try {

      // API call to to delete the dive(s). Same endpoint for one dive or many
      await deleteDives(toDelete.map((d) => d.id))

      // Update the table. Deleted dives can't stay checked
      await onChanged()

    } catch (err) {
      setError(`Couldn't delete: ${(err as Error).message}`)
    } finally {
      setDeleting(false)
      setToDelete(null)
    }
  }

  // Nothing checked and nothing to report
  if (selected.size === 0 && !error) return null

  return (
    <div className="list-actions">

      {selected.size > 0 && (
        <>
          {/* On a trip's page the dives are in a trip already, so they move to another */}
          <TripPicker prompt={`${inTrip ? 'Move' : 'Add'} ${selected.size} to trip…`} disabled={removing} onPick={moveSelected} />
          {inTrip && (
            <button className="button button-secondary button-small" onClick={removeSelected} disabled={moving || removing}>
              Remove {selected.size} from trip
            </button>
          )}
          {!inTrip && (
            <button
              className="button button-danger button-small"
              onClick={() => setToDelete(dives.filter((d) => selected.has(d.id)))}
            >
              Delete {selected.size}
            </button>
          )}
        </>
      )}

      {error && <span className="error">{error}</span>}

      {/* Confirmation dialogue for the deletion button */}
      <ConfirmDialog
        open={toDelete !== null}
        title={toDelete && toDelete.length > 1 ? `Delete ${toDelete.length} dives?` : 'Delete this dive?'}
        confirmLabel="Delete"
        danger
        busy={deleting}
        onConfirm={confirmDelete}
        onCancel={() => setToDelete(null)}
      >
        {toDelete && (
          <p>
            {/* One dive: its date, time and depth. Several: just the count is in the title */}
            {toDelete.length === 1 && (
              <>
                {formatDate(toDelete[0].start_time_local)} · {formatTime(toDelete[0].start_time_local)} · {formatDepth(toDelete[0].max_depth_m)}
                <br />
              </>
            )}
            <span className="muted">This can't be undone.</span>
          </p>
        )}
      </ConfirmDialog>
    </div>
  )
}
