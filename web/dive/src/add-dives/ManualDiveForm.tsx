import { useEffect, useRef, useState, type FormEvent, type ReactElement } from 'react'
import { useNavigate } from 'react-router'
import { createDive } from '../api'
import { parseCoordinates } from '../dive-site/coordinates'
import { detailsFromFields, EMPTY_FIELDS, newDiveFromFields, type BasicFields, type DetailFields, type ManualDiveFields } from '../dive-details/manualDive'
import BasicInputs from '../dive-details/BasicInputs'
import DetailSections from '../dive-details/DetailSections'
import Field from '../dive-details/FormField'
import PositionPicker from '../dive-site/PositionPicker'

// The Enter manually tab of the Upload dives page: a dive typed in from a logbook or memory.
// Also checks a scanned dive before saving (ScanLogbook). Opens the new dive when saved, unless onSaved is given
export default function ManualDiveForm({ mapsKey, initial = EMPTY_FIELDS, logbookScan, details = false, onFieldsChange, onSaved }: {
  mapsKey: string
  initial?: ManualDiveFields // what to start with, ex. what was read from a logbook page
  logbookScan?: { key: string, index: number } // the scan it was read from, and which dive on it
  details?: boolean // a Details tab
  onFieldsChange?: (fields: ManualDiveFields) => void // each change, ex. to keep a scanned dive's corrections
  onSaved?: (id: string) => void // instead of opening the new dive
}): ReactElement {

  // Which tab shows, with details
  const [tab, setTab] = useState<'summary' | 'details'>('summary')

  const navigate = useNavigate()

  const [fields, setFields] = useState<ManualDiveFields>(initial)
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState('')

  // Each change. The fields it started with aren't one
  useEffect(() => {
    if (fields !== initial) onFieldsChange?.(fields)
  }, [fields])

  // Set as soon as the button is pressed: saving only disables the button after the next render,
  // so a quick double-click could otherwise add the dive twice
  const submitting = useRef(false)

  // Changes one field, and clears the last error
  function set<Name extends keyof ManualDiveFields>(name: Name, value: ManualDiveFields[Name]): void {
    setFields((current) => ({ ...current, [name]: value }))
    setError('')
  }

  // Changes some of the basics (date, depth, ...), and clears the last error
  function setBasics(changes: Partial<BasicFields>): void {
    setFields((current) => ({ ...current, ...changes }))
    setError('')
  }

  // Changes some of the details, and clears the last error
  function setDetails(changes: Partial<DetailFields>): void {
    setFields((current) => ({ ...current, details: { ...current.details, ...changes } }))
    setError('')
  }

  async function handleSubmit(event: FormEvent): Promise<void> {

    // Stops the browser doing a normal form submit (page reload)
    event.preventDefault()
    if (submitting.current) return

    const dive = newDiveFromFields(fields)
    if (typeof dive === 'string') {
      setError(dive)
      // Switch to the tab with the problem
      setTab(dive === detailsFromFields(fields.details) ? 'details' : 'summary')
      return
    }

    submitting.current = true
    setSaving(true)
    try {
      const id = await createDive(logbookScan ? { ...dive, logbook_scan_key: logbookScan.key, logbook_scan_index: logbookScan.index } : dive)
      if (onSaved) onSaved(id)
      else navigate(`/dives/${id}`)
    } catch (err) {
      setError(`Couldn't add the dive: ${(err as Error).message}`)
      setSaving(false)
      submitting.current = false
    }
  }

  return (
    <form className="panel manual-dive-form" onSubmit={handleSubmit} noValidate>

      {details && (
        <div className="tabs" role="group" aria-label="Parts of the dive">
          <button type="button" aria-pressed={tab === 'summary'} className={tab === 'summary' ? 'tab active' : 'tab'} onClick={() => setTab('summary')}>Overview</button>
          <button type="button" aria-pressed={tab === 'details'} className={tab === 'details' ? 'tab active' : 'tab'} onClick={() => setTab('details')}>Details</button>
        </div>
      )}

      {/* Hidden, not removed, so the map doesn't reload */}
      <div className="manual-dive-part" hidden={tab !== 'summary'}>

        {/* When, how deep and how long, then the temperature, the water and the site */}
        <BasicInputs fields={fields} onChange={setBasics} disabled={saving} waterType={!details}>
          <Field label="Site name">
            <input className="text-input" value={fields.site} onChange={(e) => set('site', e.target.value)} placeholder="Palancar Reef" disabled={saving} />
          </Field>
        </BasicInputs>

        {/* Notes, with the map beside them */}
        <div className="form-pair">
          <Field label="Notes">
            <textarea className="text-input" rows={8} value={fields.notes} onChange={(e) => set('notes', e.target.value)} disabled={saving} />
          </Field>

          {/* Click the map or type coordinates. Without a Maps key, just typed */}
          <div className="form-field manual-dive-map">
            <span>Dive site position</span>

            <PositionPicker mapsKey={mapsKey} picked={parseCoordinates(fields.coordinates)} text={fields.coordinates}
              onTextChange={(text) => set('coordinates', text)} computer={null} near={null}
              onRemove={fields.coordinates ? () => set('coordinates', '') : undefined} disabled={saving} />
          </div>
        </div>
      </div>

      {/* The details: all optional, in metric */}
      {details && (
        <div className="manual-dive-part" hidden={tab !== 'details'}>
          <DetailSections fields={fields.details} onChange={setDetails} disabled={saving}
            water={{ value: fields.waterType, onChange: (value) => setBasics({ waterType: value }) }} />
        </div>
      )}

      <button className="button" type="submit" disabled={saving}>
        {/* Scanned: the dive is there already, just being checked */}
        {logbookScan ? (saving ? 'Saving...' : 'Save') : (saving ? 'Adding...' : 'Add dive')}
      </button>

      {error && <p className="error" role="alert">{error}</p>}
    </form>
  )
}
