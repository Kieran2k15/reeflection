import type { ReactElement } from 'react'
import type { DiveDetails } from '../api'
import { choiceLabel, DIVE_TYPES } from './diveChoices'
import { formatTemp } from '../shared/format'

// The details a dive has, as a list
export default function DiveDetailList({ details }: { details: DiveDetails }): ReactElement {

  const rows = detailRows(details)
  if (rows.length === 0) return <p className="muted">No details yet.</p>

  return (
    <dl className="detail-list">
      {rows.map(([label, value]) => (
        <div key={label}>
          <dt>{label}</dt>
          <dd>{value}</dd>
        </div>
      ))}
    </dl>
  )
}

// Each detail the dive has, as [label, value]
export function detailRows(details: DiveDetails): [string, string][] {

  const rows: [string, string | null][] = [
    ['Dive type', diveTypes(details)],
    ['Weather', choiceLabel('weather', details.weather)],
    ['Entry', choiceLabel('entry', details.entry)],
    ['Body of water', choiceLabel('body_of_water', details.body_of_water)],
    ['Air temperature', details.air_temp_c === null ? null : formatTemp(details.air_temp_c)],
    ['Surface water temperature', details.surface_temp_c === null ? null : formatTemp(details.surface_temp_c)],
    ['Visibility', visibility(details)],
    ['Waves', choiceLabel('waves', details.waves)],
    ['Current', choiceLabel('current', details.current)],
    ['Surge', choiceLabel('surge', details.surge)],
    ['Suit', choiceLabel('suit', details.suit)],
    ['Wore', wore(details)],
    ['Weight', weight(details)],
    ['Cylinder', cylinder(details)],
    ['Gas', gas(details)],
    ['Cylinder pressure', pressures(details.start_pressure_bar, details.end_pressure_bar)],
    ['Dive centre', details.dive_center],
    ['Boat', details.boat],
    ['Dive computer', details.computer],
  ]

  return rows.filter((row): row is [string, string] => row[1] !== null)
}

// "Wreck, night"
function diveTypes(details: DiveDetails): string | null {
  const labels = DIVE_TYPES.filter((kind) => details.dive_types.includes(kind.value)).map((kind) => kind.label)
  return labels.length === 0 ? null : labels.join(', ').replace(/, (\S)/g, (_, first: string) => `, ${first.toLowerCase()}`)
}

// "High, about 24 m", or either one
function visibility(details: DiveDetails): string | null {
  const parts = [choiceLabel('visibility', details.visibility), details.visibility_m === null ? null : `about ${details.visibility_m} m`]
  return joined(parts)
}

// "Hood, gloves, vest"
function wore(details: DiveDetails): string | null {
  const worn = (['hood', 'gloves', 'boots', 'vest'] as const).filter((key) => details[key])
  return worn.length === 0 ? null : worn.join(', ').replace(/^./, (first) => first.toUpperCase())
}

// "17 kg, too heavy"
function weight(details: DiveDetails): string | null {
  const parts = [details.weight_kg === null ? null : `${details.weight_kg} kg`, choiceLabel('weighting', details.weighting)?.toLowerCase() ?? null]
  return joined(parts)
}

// "Aluminium, 80 cu ft"
function cylinder(details: DiveDetails): string | null {
  const size = details.cylinder_size === null ? null : `${details.cylinder_size} ${details.cylinder_size_unit === 'cuft' ? 'cu ft' : 'L'}`
  return joined([choiceLabel('cylinder_material', details.cylinder_material), size])
}

// "Nitrox, 32% oxygen", "Trimix 21/35", "Air". Trimix with its helium unknown (ex. scanned): "Trimix, 21% oxygen"
function gas(details: DiveDetails): string | null {
  if (details.gas === 'trimix' && details.oxygen_percent !== null && details.helium_percent !== null) {
    return `Trimix ${details.oxygen_percent}/${details.helium_percent}`
  }
  if ((details.gas === 'nitrox' || details.gas === 'trimix') && details.oxygen_percent !== null) {
    return `${details.gas === 'trimix' ? 'Trimix' : 'Nitrox'}, ${details.oxygen_percent}% oxygen`
  }
  return choiceLabel('gas', details.gas)
}

// "227 → 69 bar", or just the one that's known
function pressures(start: number | null, end: number | null): string | null {
  if (start !== null && end !== null) return `${Math.round(start)} → ${Math.round(end)} bar`
  if (start !== null) return `${Math.round(start)} bar at the start`
  if (end !== null) return `${Math.round(end)} bar at the end`
  return null
}

// The parts that are known, with commas. null if none are
function joined(parts: (string | null)[]): string | null {
  const known = parts.filter((part): part is string => part !== null)
  return known.length === 0 ? null : known.join(', ')
}
