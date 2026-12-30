import { useState, type ReactElement } from 'react'
import { useNavigate } from 'react-router'
import { deleteDive, getDive, reprocessDive, updateDive, type Dive } from '../api'
import ConfirmDialog from '../shared/ConfirmDialog'

// The dive page's Settings tab: exclude from stats, re-process, delete
// onChange: gets the dive back with the new settings once they're saved, or re-read after re-processing
export default function DiveSettings({ dive, onChange }: {
  dive: Dive
  onChange: (dive: Dive) => void
}): ReactElement {

  const [saving, setSaving] = useState(false)
  const [error, setError] = useState('')

  // Re-processing is running
  const [reprocessing, setReprocessing] = useState(false)

  // Delete dive: the confirmation dialog, and whether the delete is running
  const [confirmingDelete, setConfirmingDelete] = useState(false)
  const [deleting, setDeleting] = useState(false)

  const navigate = useNavigate()

  // Delete, then the dives list (replacing this page, so Back doesn't return to it)
  async function confirmDelete(): Promise<void> {

    setDeleting(true)
    setError('')

    try {
      await deleteDive(dive.id)
      navigate('/dives', { replace: true })
    } catch (err) {
      setError(`Couldn't delete the dive: ${(err as Error).message}`)
      setDeleting(false)
      setConfirmingDelete(false)
    }
  }

  // Reads the dive's file again, then the dive itself, so the page shows the new highlights and events
  async function handleReprocess(): Promise<void> {

    setReprocessing(true)
    setError('')

    try {
      await reprocessDive(dive.id)
    } catch (err) {
      setError(`Couldn't re-process: ${(err as Error).message}`)
      setReprocessing(false)
      return
    }

    // Re-processed by now, so a failure here is only about showing it: say so, rather than suggest trying again
    try {
      const updated = await getDive(dive.id)
      if (updated) onChange(updated)
    } catch {
      setError('Re-processed. Reload the page to see the changes')
    } finally {
      setReprocessing(false)
    }
  }

  // Saves the checkbox, and only shows it as changed once the API has it
  async function handleExclude(exclude: boolean): Promise<void> {

    setSaving(true)
    setError('')

    try {
      await updateDive(dive.id, { exclude_from_stats: exclude })
      onChange({ ...dive, exclude_from_stats: exclude })
    } catch (err) {
      setError(`Couldn't save: ${(err as Error).message}`)
    } finally {
      setSaving(false)
    }
  }

  return (
    <section className="panel dive-settings-tab">

      <label className="menu-check">
        <input
          type="checkbox"
          checked={dive.exclude_from_stats}
          disabled={saving || reprocessing}
          onChange={(e) => handleExclude(e.target.checked)}
        />
        <span>Exclude from stats</span>
      </label>

      <div className="dive-settings-buttons">
        {/* Manual and scanned dives have no file to read again */}
        {dive.format !== 'manual' && dive.format !== 'logbook' && (
          <button className="button button-secondary button-small" onClick={handleReprocess} disabled={reprocessing || saving}>
            {reprocessing ? 'Re-processing...' : 'Re-process this dive'}
          </button>
        )}

        {/* Asks to confirm first */}
        <button className="button button-danger button-small" onClick={() => setConfirmingDelete(true)} disabled={saving || reprocessing}>
          Delete dive
        </button>
      </div>

      {error && <p className="error" role="alert">{error}</p>}

      <ConfirmDialog
        open={confirmingDelete}
        title="Delete this dive?"
        confirmLabel="Delete"
        danger
        busy={deleting}
        onConfirm={confirmDelete}
        onCancel={() => setConfirmingDelete(false)}
      >
        <p className="muted">It's removed from your log and stats.</p>
      </ConfirmDialog>
    </section>
  )
}
