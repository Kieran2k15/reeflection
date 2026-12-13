import { useRef, useState, type FormEvent, type ReactElement } from 'react'
import { useNavigate } from 'react-router'
import { createDive } from '../api'
import { formatCoordinates, parseCoordinates } from '../coordinates'
import { EMPTY_FIELDS, newDiveFromFields, type ManualDiveFields } from '../manualDive'
import PositionPickerMap from './PositionPickerMap'

// The Enter manually tab of the Add dives page: a dive typed in from a logbook or memory.
// Saved, it opens the new dive's page
export default function ManualDiveForm({ mapsKey }: { mapsKey: string }): ReactElement {

  const navigate = useNavigate()

  const [fields, setFields] = useState<ManualDiveFields>(EMPTY_FIELDS)
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState('')

  // Set as soon as Add dive is pressed: saving only disables the button after the next render,
  // so a quick double-click could otherwise add the dive twice
  const submitting = useRef(false)

  // Changes one field, and clears the last error
  function set<Name extends keyof ManualDiveFields>(name: Name, value: ManualDiveFields[Name]): void {
    setFields((current) => ({ ...current, [name]: value }))
    setError('')
  }

  async function handleSubmit(event: FormEvent): Promise<void> {

    // Stops the browser doing a normal form submit (page reload)
    event.preventDefault()
    if (submitting.current) return

    const dive = newDiveFromFields(fields)
    if (typeof dive === 'string') {
      setError(dive)
      return
    }

    submitting.current = true
    setSaving(true)
    try {
      const id = await createDive(dive)
      navigate(`/dives/${id}`)
    } catch (err) {
      setError(`Couldn't add the dive: ${(err as Error).message}`)
      setSaving(false)
      submitting.current = false
    }
  }

  return (
    <form className="panel manual-dive-form" onSubmit={handleSubmit} noValidate>

      {/* When, how deep and how long: required (*) */}
      <div className="form-grid">
        <Field label="Date" required>
          <input className="text-input" aria-required type="date" value={fields.date} onChange={(e) => set('date', e.target.value)} disabled={saving} />
        </Field>
        <Field label="Time in" required>
          <input className="text-input" aria-required type="time" value={fields.time} onChange={(e) => set('time', e.target.value)} disabled={saving} />
        </Field>
        <Field label="Max depth (m)" required>
          <input className="text-input" aria-required inputMode="decimal" value={fields.depth} onChange={(e) => set('depth', e.target.value)} disabled={saving} />
        </Field>
        <Field label="Dive time (min)" required>
          <input className="text-input" aria-required inputMode="decimal" value={fields.duration} onChange={(e) => set('duration', e.target.value)} disabled={saving} />
        </Field>
      </div>

      {/* Optional */}
      <div className="form-grid">
        {/* The normal keyboard: phones' decimal keypads have no minus key, and cold water can be below 0 °C */}
        <Field label="Minimum water temperature (°C)">
          <input className="text-input" value={fields.temperature} onChange={(e) => set('temperature', e.target.value)} disabled={saving} />
        </Field>
        <Field label="Water type">
          <select className="text-input" value={fields.waterType} onChange={(e) => set('waterType', e.target.value === 'fresh' ? 'fresh' : 'salt')} disabled={saving}>
            <option value="salt">Salt</option>
            <option value="fresh">Fresh</option>
          </select>
        </Field>
        <Field label="Site name">
          <input className="text-input" value={fields.site} onChange={(e) => set('site', e.target.value)} placeholder="Palancar Reef" disabled={saving} />
        </Field>
      </div>

      {/* Notes, with the map beside them */}
      <div className="form-pair">
        <Field label="Notes">
          <textarea className="text-input" rows={4} value={fields.notes} onChange={(e) => set('notes', e.target.value)} disabled={saving} />
        </Field>

        {/* Click to place the dive. The API names its location from the point */}
        {mapsKey && (
          <div className="form-field manual-dive-map">
            <span>Dive site position</span>

            {/* Remove pin sits over the map's corner, so it doesn't change the row's height when it appears */}
            <div className="manual-dive-map-frame">
              <PositionPickerMap
                mapsKey={mapsKey}
                picked={parseCoordinates(fields.coordinates)}
                computer={null}
                near={null}
                onPick={(position) => set('coordinates', formatCoordinates(position))}
              />
              {fields.coordinates && (
                <button type="button" className="button button-secondary button-small manual-dive-map-remove" onClick={() => set('coordinates', '')} disabled={saving}>
                  Remove pin
                </button>
              )}
            </div>
          </div>
        )}
      </div>

      <button className="button" type="submit" disabled={saving}>
        {saving ? 'Adding...' : 'Add dive'}
      </button>

      {error && <p className="error" role="alert">{error}</p>}
    </form>
  )
}

// A label above its input. Wrapping the input in the label ties them together for screen readers.
// Required ones get a * from the CSS, so the label itself stays "Date" (the input says it's required)
function Field({ label, required = false, children }: { label: string, required?: boolean, children: ReactElement }): ReactElement {
  return (
    <label className="form-field">
      <span className={required ? 'required' : undefined}>{label}</span>
      {children}
    </label>
  )
}
