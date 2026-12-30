import { useEffect, useState, type ReactElement } from 'react'
import { batchUpdateDives, listDives, type Dive } from '../api'
import ConfirmDialog from '../shared/ConfirmDialog'
import DiveChecklist from './DiveChecklist'

// "+ Add dives" on a trip's page: pick dives (DiveChecklist) to put in this trip.
// Dives already in this trip aren't listed. Picking a dive from another trip moves it here
export default function AddDivesDialog({ tripId, open, onClose, onAdded }: {
  tripId: string
  open: boolean
  onClose: () => void
  onAdded: () => void // the page loads its dives again
}): ReactElement {

  // Every dive not in this trip, newest first. null = still loading
  const [dives, setDives] = useState<Dive[] | null>(null)

  // IDs of the dives picked
  const [chosen, setChosen] = useState<Set<string>>(new Set())

  const [saving, setSaving] = useState(false)
  const [error, setError] = useState('')

  // Start fresh each time the dialog opens, and load the dives
  useEffect(() => {

    if (!open) return

    setChosen(new Set())
    setError('')
    setDives(null)

    // Stops a slow answer from an earlier opening overwriting this one
    let ignore = false

    listDives()
      .then((list) => { if (!ignore) setDives(list.filter((dive) => dive.trip_id !== tripId)) })
      .catch((err) => { if (!ignore) setError(err.message) })

    return () => { ignore = true }
  }, [open, tripId])

  // Puts the picked dives in this trip. Nothing to do until the dives have loaded (or if they failed to)
  async function save(): Promise<void> {

    if (dives === null) return

    if (chosen.size === 0) {
      setError('Pick at least one dive')
      return
    }

    setSaving(true)
    setError('')

    try {
      await batchUpdateDives([...chosen], { trip_id: tripId })
      onAdded()
    } catch (err) {
      setError(`Couldn't add the dives: ${(err as Error).message}`)
    } finally {
      setSaving(false)
    }
  }

  const label = chosen.size === 0 ? 'Add dives' : `Add ${chosen.size} ${chosen.size === 1 ? 'dive' : 'dives'}`

  return (
    <ConfirmDialog open={open} title="Add dives to this trip" confirmLabel={label} busy={saving} onConfirm={save} onCancel={onClose}>
      <div className="new-trip">
        {/* The dives to pick from. Mounted once they've loaded, so it starts fresh each time the dialog opens */}
        {dives === null && !error && <p className="muted">Loading dives...</p>}
        {dives !== null && <DiveChecklist dives={dives} chosen={chosen} setChosen={setChosen} disabled={saving} />}

        {error && <p className="error">{error}</p>}
      </div>
    </ConfirmDialog>
  )
}
