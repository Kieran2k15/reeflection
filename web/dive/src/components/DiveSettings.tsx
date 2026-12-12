import { useRef, useState, type ReactElement } from 'react'
import { getDive, reprocessDive, updateDive, type Dive } from '../api'
import { useDismiss } from '../useDismiss'

// Settings for one dive: a gear button on the dive page, with a dropdown under it.
// Exclude from stats, and Re-process (reads the dive's file again, ex. after the analysis learns something new)
// onChange: gets the dive back with the new settings once they're saved, or re-read after re-processing
export default function DiveSettings({ dive, onChange }: {
  dive: Dive
  onChange: (dive: Dive) => void
}): ReactElement {

  const [open, setOpen] = useState(false)
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState('')

  // The dropdown and its button, to tell clicks inside it from clicks elsewhere
  const menuRef = useRef<HTMLDivElement>(null)
  useDismiss(menuRef, open, () => setOpen(false))

  // Re-processing is running
  const [reprocessing, setReprocessing] = useState(false)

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
      setOpen(false)
    } catch (err) {
      setError(`Re-processed, but couldn't load the changes: ${(err as Error).message}. Reload the page to see them`)
    } finally {
      setReprocessing(false)
    }
  }

  // Saves the checkbox, and only shows it as changed once the API has it
  async function handleExclude(exclude: boolean) {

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

    <div className="dive-settings" ref={menuRef}>

      <button
        className="icon-button"
        onClick={() => setOpen(!open)}
        aria-expanded={open}
        aria-label="Dive settings"
        title="Dive settings"
      >
        <GearIcon />
      </button>

      {open && (
        <div className="menu">

          <label className="menu-check">
            <input
              type="checkbox"
              checked={dive.exclude_from_stats}
              disabled={saving || reprocessing}
              onChange={(e) => handleExclude(e.target.checked)}
            />
            <span>
              Exclude from stats
              <span className="menu-hint">Leaves this dive out of the Summary totals and records, ex. a pool session</span>
            </span>
          </label>

          {/* Reads the dive's file again with the latest parser and analysis.
              A plain button: the dropdown also has a checkbox, so it isn't a menu for screen readers */}
          <button className="menu-item" onClick={handleReprocess} disabled={reprocessing || saving}>
            {reprocessing ? 'Re-processing...' : 'Re-process this dive'}
          </button>

          {error && <div className="menu-status error">{error}</div>}
        </div>
      )}
    </div>
  )
}

// Gear outline, from Lucide's settings icon (ISC licence). Also used by TripSettings
export function GearIcon(): ReactElement {
  return (
    <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <path d="M12.22 2h-.44a2 2 0 0 0-2 2v.18a2 2 0 0 1-1 1.73l-.43.25a2 2 0 0 1-2 0l-.15-.08a2 2 0 0 0-2.73.73l-.22.38a2 2 0 0 0 .73 2.73l.15.1a2 2 0 0 1 1 1.72v.51a2 2 0 0 1-1 1.74l-.15.09a2 2 0 0 0-.73 2.73l.22.38a2 2 0 0 0 2.73.73l.15-.08a2 2 0 0 1 2 0l.43.25a2 2 0 0 1 1 1.73V20a2 2 0 0 0 2 2h.44a2 2 0 0 0 2-2v-.18a2 2 0 0 1 1-1.73l.43-.25a2 2 0 0 1 2 0l.15.08a2 2 0 0 0 2.73-.73l.22-.39a2 2 0 0 0-.73-2.73l-.15-.08a2 2 0 0 1-1-1.74v-.5a2 2 0 0 1 1-1.74l.15-.09a2 2 0 0 0 .73-2.73l-.22-.38a2 2 0 0 0-2.73-.73l-.15.08a2 2 0 0 1-2 0l-.43-.25a2 2 0 0 1-1-1.73V4a2 2 0 0 0-2-2z" />
      <circle cx="12" cy="12" r="3" />
    </svg>
  )
}
