import type { ReactElement } from 'react'
import { CHOICES, DIVE_TYPES, type ChoiceKey } from '../diveChoices'
import type { DetailFields, WoreKey } from '../manualDive'
import ChoiceButtons from './ChoiceButtons'
import Field from './FormField'
import GasPicker from './GasPicker'
import TagButtons from './TagButtons'
import WaterTypeButtons from './WaterTypeButtons'

// The detail fields, in sections. Used by ManualDiveForm and DiveDetailsEditor
export default function DetailSections({ fields, onChange, disabled, water }: {
  fields: DetailFields
  onChange: (changes: Partial<DetailFields>) => void
  disabled: boolean
  // Salt or fresh, under Conditions. Manual and scanned dives only
  water?: { value: 'salt' | 'fresh', onChange: (value: 'salt' | 'fresh') => void }
}): ReactElement {

  // A choice's buttons, by its key
  const choice = (key: ChoiceKey, label: string): ReactElement => (
    <ChoiceButtons label={label} options={CHOICES[key]} value={fields[key]} onChange={(value) => onChange({ [key]: value })} disabled={disabled} />
  )

  // A text or number box, by its key
  const box = (key: Exclude<keyof DetailFields, WoreKey | 'dive_types'>, label: string, number = false, placeholder = ''): ReactElement => (
    <Field label={label}>
      <input className="text-input" inputMode={number ? 'decimal' : undefined} value={fields[key]} placeholder={placeholder}
        onChange={(e) => onChange({ [key]: e.target.value })} disabled={disabled} />
    </Field>
  )

  return (
    <>
      {/* Dive type first, no heading */}
      <section className="detail-section">
        <TagButtons label="Dive type" options={DIVE_TYPES} values={fields.dive_types} disabled={disabled}
          onChange={(values) => onChange({ dive_types: values as DetailFields['dive_types'] })} />
      </section>

      <section className="detail-section">
        <h3>Conditions</h3>
        {choice('weather', 'Weather')}
        {choice('entry', 'Entry')}
        {choice('body_of_water', 'Body of water')}
        {water && <WaterTypeButtons value={water.value} onChange={water.onChange} disabled={disabled} />}
        {choice('waves', 'Waves')}
        {choice('current', 'Current')}
        {choice('surge', 'Surge')}
        {choice('visibility', 'Visibility')}
        {/* Normal keyboard: decimal keypads have no minus key */}
        <div className="form-grid">
          {box('visibility_m', 'Visibility estimate (m)', true)}
          {box('air_temp_c', 'Air temperature (°C)')}
          {box('surface_temp_c', 'Surface water temperature (°C)')}
        </div>
      </section>

      <section className="detail-section">
        <h3>Exposure protection</h3>
        {choice('suit', 'Suit')}
        <fieldset className="choice-buttons" disabled={disabled}>
          <legend>Wore</legend>
          <div className="choice-buttons-row">
            {(['hood', 'gloves', 'boots', 'vest'] as WoreKey[]).map((key) => (
              <label key={key} className="wore-check">
                <input type="checkbox" checked={fields[key]} onChange={(e) => onChange({ [key]: e.target.checked })} />
                {key[0].toUpperCase() + key.slice(1)}
              </label>
            ))}
          </div>
        </fieldset>
      </section>

      <section className="detail-section">
        <h3>Weight</h3>
        <div className="form-grid">{box('weight_kg', 'Weight (kg)', true)}</div>
        {choice('weighting', 'Weighting')}
      </section>

      <section className="detail-section">
        <h3>Cylinder and gas</h3>
        {choice('cylinder_material', 'Material')}
        <div className="form-grid">
          {box('cylinder_size', 'Size', true, '11.1 or 80')}
          {choice('cylinder_size_unit', 'Size unit')}
        </div>
        <GasPicker fields={fields} onChange={onChange} disabled={disabled} />
        <div className="form-grid">
          {box('start_pressure_bar', 'Start pressure (bar)', true)}
          {box('end_pressure_bar', 'End pressure (bar)', true)}
        </div>
      </section>

      <section className="detail-section">
        <h3>Dive centre, boat and computer</h3>
        <div className="form-grid">
          {box('dive_center', 'Dive centre')}
          {box('boat', 'Boat')}
          {box('computer', 'Dive computer', false, 'Shearwater Perdix')}
        </div>
      </section>
    </>
  )
}
