import type { NewDive } from './api'
import { parseCoordinates } from './coordinates'

// What's typed into the manual dive form, as text. Date and time from the browser's pickers ("2026-12-11", "11:49")
export type ManualDiveFields = {
  date: string
  time: string
  depth: string // metres
  duration: string // minutes
  temperature: string // °C, optional
  waterType: 'salt' | 'fresh'
  site: string
  coordinates: string // ex. "8.6533, 97.6452", picked on the map. Optional
  notes: string
}

export const EMPTY_FIELDS: ManualDiveFields = {
  date: '', time: '', depth: '', duration: '', temperature: '', waterType: 'salt', site: '', coordinates: '', notes: '',
}

// The dive to send, or what's missing. The API checks the values themselves (ex. how deep is too deep).
// No location: the API names it from the position, and it can be typed on the dive's page
export function newDiveFromFields(fields: ManualDiveFields): NewDive | string {

  if (!fields.date || !fields.time) return 'Enter the date and time of the dive'

  const depth = numberFrom(fields.depth)
  if (depth === null) return 'Enter the max depth in metres'

  const minutes = numberFrom(fields.duration)
  if (minutes === null) return 'Enter the dive time in minutes'

  const temperature = numberFrom(fields.temperature)
  if (fields.temperature.trim() !== '' && temperature === null) return 'Enter the water temperature as a number'

  // Picked on the map, so always readable when it's there
  const position = parseCoordinates(fields.coordinates)

  const dive: NewDive = {
    start_time_local: `${fields.date}T${fields.time}:00`,
    duration_seconds: Math.round(minutes * 60),
    max_depth_m: depth,
    water_type: fields.waterType,
  }

  // Optional ones only when filled in
  if (temperature !== null) dive.min_temp_c = temperature
  if (fields.site.trim()) dive.site_name = fields.site.trim()
  if (fields.notes.trim()) dive.dive_notes = fields.notes.trim()
  if (position) dive.position = { latitude: position.lat, longitude: position.lng }

  return dive
}

// A number typed in, or null if it's empty or not a number. Number('') would be 0.
// A decimal comma works too ("24,7"): it's what phones set to many regions type
function numberFrom(text: string): number | null {
  if (text.trim() === '') return null
  const value = Number(text.replace(',', '.'))
  return Number.isFinite(value) ? value : null
}
