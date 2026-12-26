import { useState, type ReactElement } from 'react'
import type { DetailFields } from '../manualDive'

type GasFields = Pick<DetailFields, 'gas' | 'oxygen_percent' | 'helium_percent'>

// The gas buttons: the usual mixes, then nitrox with its own percent, trimix and rebreather
const PRESETS: { name: string, label: string, gas: string, oxygen: string }[] = [
  { name: 'air', label: 'Air', gas: 'air', oxygen: '21' },
  { name: 'ean32', label: 'EAN32', gas: 'nitrox', oxygen: '32' },
  { name: 'ean36', label: 'EAN36', gas: 'nitrox', oxygen: '36' },
  { name: 'ean40', label: 'EAN40', gas: 'nitrox', oxygen: '40' },
  { name: 'nitrox', label: 'Nitrox (other %)', gas: 'nitrox', oxygen: '' },
  { name: 'trimix', label: 'Trimix', gas: 'trimix', oxygen: '' },
  { name: 'rebreather', label: 'Rebreather', gas: 'rebreather', oxygen: '' },
]

// The gas: a button per usual mix, and percents to type for the others. Pressing the picked one clears it
export default function GasPicker({ fields, onChange, disabled = false }: {
  fields: GasFields
  onChange: (changes: Partial<GasFields>) => void
  disabled?: boolean
}): ReactElement {

  // Keeps Nitrox (other %) picked while typing, ex. 32.5 passes through 32 (EAN32)
  const [otherNitrox, setOtherNitrox] = useState(pickedPreset(fields) === 'nitrox')

  const picked = otherNitrox && fields.gas === 'nitrox' ? 'nitrox' : pickedPreset(fields)
  const nitrogen = nitrogenPercent(fields)

  function pick(name: string): void {
    const preset = PRESETS.find((candidate) => candidate.name === name)!
    setOtherNitrox(name === 'nitrox' && name !== picked)
    if (name === picked) onChange({ gas: '', oxygen_percent: '', helium_percent: '' })
    else onChange({ gas: preset.gas, oxygen_percent: preset.oxygen, helium_percent: '' })
  }

  return (
    <fieldset className="choice-buttons" disabled={disabled}>
      <legend>Gas</legend>
      <div className="choice-buttons-row">
        {PRESETS.map((preset) => (
          <button key={preset.name} type="button" className={preset.name === picked ? 'choice active' : 'choice'}
            aria-pressed={preset.name === picked} onClick={() => pick(preset.name)}>
            {preset.label}
          </button>
        ))}
      </div>

      {/* The percents to type: nitrox other than the usual ones, and trimix */}
      {(picked === 'nitrox' || picked === 'trimix') && (
        <div className="gas-percents">
          <label className="form-field">
            <span>Oxygen (%)</span>
            <input className="text-input" inputMode="decimal" value={fields.oxygen_percent} onChange={(e) => onChange({ oxygen_percent: e.target.value })} />
          </label>
          {picked === 'trimix' && (
            <label className="form-field">
              <span>Helium (%)</span>
              <input className="text-input" inputMode="decimal" value={fields.helium_percent} onChange={(e) => onChange({ helium_percent: e.target.value })} />
            </label>
          )}
          {nitrogen !== null && <span className="muted">Nitrogen {nitrogen}%</span>}
        </div>
      )}
    </fieldset>
  )
}

// Which button matches the gas. '' for none
export function pickedPreset(fields: GasFields): string {
  if (!fields.gas) return ''
  const preset = PRESETS.find((candidate) => candidate.gas === fields.gas && candidate.oxygen !== '' && candidate.oxygen === fields.oxygen_percent.trim())
  if (preset) return preset.name
  return fields.gas === 'air' ? 'air' : fields.gas
}

// The nitrogen left after the oxygen and helium, or null until they're numbers. Trimix needs its helium
function nitrogenPercent(fields: GasFields): number | null {
  if (fields.oxygen_percent.trim() === '' || (fields.gas === 'trimix' && fields.helium_percent.trim() === '')) return null
  const oxygen = Number(fields.oxygen_percent.replace(',', '.'))
  const helium = fields.helium_percent.trim() === '' ? 0 : Number(fields.helium_percent.replace(',', '.'))
  if (!Number.isFinite(oxygen) || !Number.isFinite(helium)) return null
  return Math.round((100 - oxygen - helium) * 10) / 10
}
