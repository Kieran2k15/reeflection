import { useState, type ReactElement } from 'react'
import { getDive, updateDive, type Dive, type DiveChanges } from '../api'
import { basicFieldsFrom, basicsFromFields, detailFieldsFrom, detailsFromFields, type BasicFields, type DetailFields } from './manualDive'
import { useLeaveWarning } from '../shared/useLeaveWarning'
import BasicInputs from './BasicInputs'
import DetailSections from './DetailSections'
import DiveDetailList from './DiveDetailList'

// basics is null for dive computer dives (they come from the file)
type EditFields = { basics: BasicFields | null, details: DetailFields }

// The Details tab: the details, and editing them (with the basics, for manual and scanned dives)
export default function DiveDetailsEditor({ dive, onChange }: {
  dive: Dive
  onChange: (dive: Dive) => void // the dive, read again once a change is saved
}): ReactElement {

  // Typed in or scanned: its basics can be changed
  const basicsEditable = dive.format === 'manual' || dive.format === 'logbook'

  // The fields being edited, or null when not editing
  const [fields, setFields] = useState<EditFields | null>(null)
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState('')

  useLeaveWarning(fields !== null, "Your changes to the dive aren't saved. Leave anyway?")

  // Changes some of the basics or details, and clears the last error
  function changeBasics(changes: Partial<BasicFields>): void {
    setFields((current) => (current?.basics ? { ...current, basics: { ...current.basics, ...changes } } : current))
    setError('')
  }

  function changeDetails(changes: Partial<DetailFields>): void {
    setFields((current) => current && { ...current, details: { ...current.details, ...changes } })
    setError('')
  }

  // Saves everything in one change, then reads the dive again so the page shows it
  async function save(): Promise<void> {

    if (!fields) return
    const changes: DiveChanges = {}

    if (fields.basics) {
      const basics = basicsFromFields(fields.basics)
      if (typeof basics === 'string') {
        setError(basics)
        return
      }
      // Unchanged, keep the exact seconds (the form shows tenths of a minute, and the time without seconds)
      const shown = basicFieldsFrom(dive)
      if (fields.basics.duration === shown.duration) basics.duration_seconds = dive.duration_seconds
      if (fields.basics.time === shown.time) basics.dive_time = dive.dive_time
      changes.basics = basics
    }

    const details = detailsFromFields(fields.details)
    if (typeof details === 'string') {
      setError(details)
      return
    }
    changes.details = details

    setSaving(true)
    setError('')

    try {
      await updateDive(dive.id, changes)
    } catch (err) {
      setError(`Couldn't save the changes: ${(err as Error).message}`)
      setSaving(false)
      return
    }

    // Saved by now, so a failure here is only about showing it
    setFields(null)
    try {
      const updated = await getDive(dive.id)
      if (updated) onChange(updated)
    } catch {
      setError('Saved. Reload the page to see the changes')
    } finally {
      setSaving(false)
    }
  }

  if (!fields) {
    return (
      <div className="details-editor">
        <DiveDetailList details={dive} />
        <div>
          <button className="button button-secondary button-small"
            onClick={() => setFields({ basics: basicsEditable ? basicFieldsFrom(dive) : null, details: detailFieldsFrom(dive) })}>
            {basicsEditable ? 'Edit dive' : 'Edit details'}
          </button>
        </div>
        {error && <p className="error" role="alert">{error}</p>}
      </div>
    )
  }

  return (
    <form className="details-editor" onSubmit={(e) => { e.preventDefault(); save() }}>
      {fields.basics && (
        <section className="detail-section">
          <BasicInputs fields={fields.basics} onChange={changeBasics} disabled={saving} waterType={false} />
        </section>
      )}
      <DetailSections fields={fields.details} onChange={changeDetails} disabled={saving}
        water={fields.basics ? { value: fields.basics.waterType, onChange: (value) => changeBasics({ waterType: value }) } : undefined} />
      <div className="details-editor-buttons">
        <button className="button" type="submit" disabled={saving}>{saving ? 'Saving...' : 'Save'}</button>
        <button className="button button-secondary" type="button" onClick={() => { setFields(null); setError('') }} disabled={saving}>Cancel</button>
      </div>
      {error && <p className="error" role="alert">{error}</p>}
    </form>
  )
}
