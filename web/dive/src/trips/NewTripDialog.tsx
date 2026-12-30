import { useEffect, useRef, useState, type ReactElement } from 'react'
import { batchUpdateDives, createTrip, getTrip, listDives, renameTrip, type Dive, type Trip } from '../api'
import ConfirmDialog from '../shared/ConfirmDialog'
import DiveChecklist from './DiveChecklist'

// "+ Add trip" on the Trips page: a dialog to name the trip and pick its dives (DiveChecklist)
export default function NewTripDialog({ open, onClose, onCreated }: {
  open: boolean
  onClose: () => void
  onCreated: (trip: Trip) => void
}): ReactElement {

  // Every dive, newest first. null = still loading
  const [dives, setDives] = useState<Dive[] | null>(null)

  const [name, setName] = useState('')

  // IDs of the dives picked for the trip
  const [chosen, setChosen] = useState<Set<string>>(new Set())

  const [saving, setSaving] = useState(false)
  const [error, setError] = useState('')

  // The trip, once created. If adding its dives fails, trying again reuses it rather than making another
  const created = useRef<Trip | null>(null)

  // Start fresh each time the dialog opens, and load the dives
  useEffect(() => {

    if (!open) return

    setName('')
    setChosen(new Set())
    setError('')
    setDives(null)
    created.current = null

    // Stops a slow answer from an earlier opening overwriting this one
    let ignore = false

    listDives()
      .then((list) => { if (!ignore) setDives(list) })
      .catch((err) => { if (!ignore) setError(err.message) })

    return () => { ignore = true }
  }, [open])

  // Creates the trip, puts the chosen dives in it, then reads it back for its dates and dive count
  async function save(): Promise<void> {

    // Add trip is greyed out until there's a name, and Enter does nothing
    const trimmed = name.trim()
    if (!trimmed) return

    setSaving(true)
    setError('')

    try {

      // Created on the first try only. A retry with a different name renames it
      let trip = created.current ?? await createTrip(trimmed)
      created.current = trip
      if (trip.name !== trimmed) {
        await renameTrip(trip.id, trimmed)
        trip = { ...trip, name: trimmed }
        created.current = trip
      }

      if (chosen.size > 0) {
        await batchUpdateDives([...chosen], { trip_id: trip.id })
      }

      // Best-effort: the trip and its dives are saved by now, so a failed read shows the trip as created (the page reloads its list)
      onCreated((await getTrip(trip.id).catch(() => null)) ?? trip)
    } catch (err) {
      setError(`Couldn't add the trip: ${(err as Error).message}`)
    } finally {
      setSaving(false)
    }
  }

  // Cancel. If the trip was made but its dives couldn't be added, the page still needs to show it
  function cancel(): void {
    if (created.current) onCreated(created.current)
    else onClose()
  }

  return (
    <ConfirmDialog open={open} title="New trip" confirmLabel="Add trip" busy={saving} confirmDisabled={!name.trim()} onConfirm={save} onCancel={cancel}>
      <div className="new-trip">

        {/* The trip's name. Enter adds the trip */}
        <input
          className="text-input"
          value={name}
          onChange={(e) => setName(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === 'Enter') {
              e.preventDefault()
              save()
            }
          }}
          placeholder="Trip name, ex. Raja Ampat"
          maxLength={100}
          disabled={saving}
          aria-label="Trip name"
        />

        {/* The dives to pick from. Mounted once they've loaded, so it starts fresh each time the dialog opens */}
        {dives === null && !error && <p className="muted">Loading dives...</p>}
        {dives !== null && <DiveChecklist dives={dives} chosen={chosen} setChosen={setChosen} disabled={saving} />}

        {error && <p className="error">{error}</p>}
      </div>
    </ConfirmDialog>
  )
}
