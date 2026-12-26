import type { ReactElement, ReactNode } from 'react'
import type { BasicFields } from '../manualDive'
import Field from './FormField'
import WaterTypeButtons from './WaterTypeButtons'

// Date, time, depth, dive time, temperature and water, for manual and scanned dives. children go after them
export default function BasicInputs({ fields, onChange, disabled, waterType = true, children }: {
  fields: BasicFields
  onChange: (changes: Partial<BasicFields>) => void
  disabled: boolean
  waterType?: boolean // false when DetailSections shows it
  children?: ReactNode
}): ReactElement {
  return (
    <>
      {/* When, how deep and how long: required (*) */}
      <div className="form-grid">
        <Field label="Date" required>
          <input className="text-input" aria-required type="date" value={fields.date} onChange={(e) => onChange({ date: e.target.value })} disabled={disabled} />
        </Field>
        {/* Optional: logbooks often have only the date */}
        <Field label="Time in">
          <input className="text-input" type="time" value={fields.time} onChange={(e) => onChange({ time: e.target.value })} disabled={disabled} />
        </Field>
        <Field label="Max depth (m)" required>
          <input className="text-input" aria-required inputMode="decimal" value={fields.depth} onChange={(e) => onChange({ depth: e.target.value })} disabled={disabled} />
        </Field>
        <Field label="Dive time (min)" required>
          <input className="text-input" aria-required inputMode="decimal" value={fields.duration} onChange={(e) => onChange({ duration: e.target.value })} disabled={disabled} />
        </Field>
      </div>

      {/* Optional */}
      <div className="form-grid">
        {/* Normal keyboard: decimal keypads have no minus key */}
        <Field label="Bottom temperature (°C)">
          <input className="text-input" value={fields.temperature} onChange={(e) => onChange({ temperature: e.target.value })} disabled={disabled} />
        </Field>
        {waterType && <WaterTypeButtons value={fields.waterType} onChange={(value) => onChange({ waterType: value })} disabled={disabled} />}
        {children}
      </div>
    </>
  )
}
