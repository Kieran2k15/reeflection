import type { Dive, DiveBasics, DiveDetails, DiveType, NewDive, ScannedDive } from '../api'
import { formatCoordinates, parseCoordinates } from '../dive-site/coordinates'
import { CHOICES, type ChoiceKey } from './diveChoices'

// What's typed into the manual dive form, as text. Date and time from the browser's pickers ("2026-12-11", "11:49")
export type ManualDiveFields = {
  date: string
  time: string
  depth: string // metres
  duration: string // minutes
  temperature: string // °C, optional
  waterType: 'salt' | 'fresh'
  site: string
  coordinates: string // ex. "8.6533, 97.6452", picked on the map or typed. Optional
  notes: string

  details: DetailFields // the details (Details tab), all optional
}

// The details as form text, by API name: '' when unset, booleans for hood, gloves, boots and vest
export type DetailFields = Record<TextKey | NumberKey | ChoiceKey, string> & Record<WoreKey, boolean> & { dive_types: DiveType[] }

type TextKey = 'computer' | 'boat' | 'dive_center'
type NumberKey = 'air_temp_c' | 'surface_temp_c' | 'visibility_m' | 'weight_kg' | 'cylinder_size' | 'oxygen_percent' | 'helium_percent'
  | 'start_pressure_bar' | 'end_pressure_bar'
export type WoreKey = 'hood' | 'gloves' | 'boots' | 'vest'

const TEXT_KEYS: TextKey[] = ['computer', 'boat', 'dive_center']
const CHOICE_KEYS = Object.keys(CHOICES) as ChoiceKey[]
const WORE_KEYS: WoreKey[] = ['hood', 'gloves', 'boots', 'vest']

// The numbers, and what to say when one isn't a number
const NUMBER_PROBLEMS: Record<NumberKey, string> = {
  air_temp_c: 'Enter the air temperature as a number',
  surface_temp_c: 'Enter the surface water temperature as a number',
  visibility_m: 'Enter the visibility in metres as a number',
  weight_kg: 'Enter the weight in kg as a number',
  cylinder_size: 'Enter the cylinder size as a number',
  oxygen_percent: 'Enter the oxygen percent as a number',
  helium_percent: 'Enter the helium percent as a number',
  start_pressure_bar: 'Enter the start pressure in bar as a number',
  end_pressure_bar: 'Enter the end pressure in bar as a number',
}
const NUMBER_KEYS = Object.keys(NUMBER_PROBLEMS) as NumberKey[]

export const EMPTY_DETAILS: DetailFields = {
  ...Object.fromEntries([...TEXT_KEYS, ...NUMBER_KEYS, ...CHOICE_KEYS].map((key) => [key, ''])) as Record<TextKey | NumberKey | ChoiceKey, string>,
  hood: false, gloves: false, boots: false, vest: false,
  dive_types: [],
}

export const EMPTY_FIELDS: ManualDiveFields = {
  date: '', time: '', depth: '', duration: '', temperature: '', waterType: 'salt', site: '', coordinates: '', notes: '',
  details: EMPTY_DETAILS,
}

// The basics as typed: when, how long, how deep, how cold, and the water (BasicInputs)
export type BasicFields = Pick<ManualDiveFields, 'date' | 'time' | 'depth' | 'duration' | 'temperature' | 'waterType'>

// The dive to send, or what's missing. The API checks the values themselves (ex. how deep is too deep).
// No location: the API names it from the position, and it can be typed on the dive's page
export function newDiveFromFields(fields: ManualDiveFields): NewDive | string {

  const basics = basicsFromFields(fields)
  if (typeof basics === 'string') return basics

  // Picked on the map or typed: typed ones might not read as a position
  const position = parseCoordinates(fields.coordinates)
  if (fields.coordinates.trim() && !position) return 'Enter coordinates like 8.6533, 97.6452'

  const dive: NewDive = { ...basics }

  // Optional ones only when filled in
  if (fields.site.trim()) dive.site_name = fields.site.trim()
  if (fields.notes.trim()) dive.dive_notes = fields.notes.trim()
  if (position) dive.position = { latitude: position.lat, longitude: position.lng }

  // The details, the same way
  const details = detailsFromFields(fields.details)
  if (typeof details === 'string') return details

  return { ...dive, ...details }
}

// The basics to send, or what's missing. The time and temperature are optional
export function basicsFromFields(fields: BasicFields): DiveBasics | string {

  if (!fields.date) return 'Enter the date of the dive'

  const depth = numberFrom(fields.depth)
  if (depth === null) return 'Enter the max depth in metres'

  const minutes = numberFrom(fields.duration)
  if (minutes === null) return 'Enter the dive time in minutes'

  const temperature = numberFrom(fields.temperature)
  if (fields.temperature.trim() !== '' && temperature === null) return 'Enter the bottom temperature as a number'

  const basics: DiveBasics = {
    dive_date: fields.date,
    dive_time: fields.time ? `${fields.time}:00` : null,
    duration_seconds: Math.round(minutes * 60),
    max_depth_m: depth,
    water_type: fields.waterType,
  }
  if (temperature !== null) basics.min_temp_c = temperature

  return basics
}

// A saved dive's basics as form text
export function basicFieldsFrom(dive: Dive): BasicFields {
  return {
    date: dive.dive_date,
    time: dive.dive_time?.slice(0, 5) ?? '',
    depth: String(dive.max_depth_m),
    duration: String(Math.round(dive.duration_seconds / 6) / 10),
    temperature: dive.min_temp_c === null ? '' : String(dive.min_temp_c),
    waterType: dive.water_type === 'fresh' ? 'fresh' : 'salt',
  }
}

// The details to send: only what's filled in, ticked or picked. Or what's wrong
export function detailsFromFields(fields: DetailFields): Partial<DiveDetails> | string {

  const details: Record<string, string | number | boolean | DiveType[]> = {}

  for (const key of TEXT_KEYS) {
    if (fields[key].trim()) details[key] = fields[key].trim()
  }
  for (const key of NUMBER_KEYS) {
    if (fields[key].trim() === '') continue
    const value = numberFrom(fields[key])
    if (value === null) return NUMBER_PROBLEMS[key]
    details[key] = value
  }
  for (const key of CHOICE_KEYS) {
    if (fields[key]) details[key] = fields[key]
  }
  for (const key of WORE_KEYS) {
    if (fields[key]) details[key] = true
  }
  if (fields.dive_types.length > 0) details.dive_types = fields.dive_types

  // Litres unless cu ft was picked. No unit without a size
  if (details.cylinder_size === undefined) delete details.cylinder_size_unit
  else details.cylinder_size_unit ??= 'l'

  return details as Partial<DiveDetails>
}

// One decimal place, ex. 9.25068 is "9.3". '' for none
function oneDecimal(value: number | null | undefined): string {
  return value == null ? '' : String(Math.round(value * 10) / 10)
}

// A number typed in, or null if it's empty or not a number. Number('') would be 0.
// A decimal comma works too ("24,7"): it's what phones set to many regions type
function numberFrom(text: string): number | null {
  if (text.trim() === '') return null
  const value = Number(text.replace(',', '.'))
  return Number.isFinite(value) ? value : null
}

// A scanned dive as form text. Unread fields stay blank, salt water by default
export function fieldsFromScan(scanned: ScannedDive): ManualDiveFields {
  return {
    ...EMPTY_FIELDS,
    date: scanned.date ?? '',
    time: scanned.time_in ?? '',
    depth: oneDecimal(scanned.max_depth_m),
    // Two places keep the seconds: 22:20 is 22.33
    duration: scanned.dive_time_minutes == null ? '' : String(Math.round(scanned.dive_time_minutes * 100) / 100),
    temperature: oneDecimal(scanned.min_temp_c),
    waterType: scanned.water_type ?? 'salt',
    site: scanned.site_name ?? '',
    details: detailFieldsFrom(scanned),
    // == null also catches a missing field
    coordinates: scanned.latitude == null || scanned.longitude == null ? '' : formatCoordinates({ lat: scanned.latitude, lng: scanned.longitude }),
    notes: scanned.notes ?? '',
  }
}

// Details as form fields, numbers to one decimal place
export function detailFieldsFrom(details: Partial<DiveDetails>): DetailFields {

  const fields: DetailFields = { ...EMPTY_DETAILS }

  for (const key of TEXT_KEYS) fields[key] = details[key] ?? ''
  for (const key of CHOICE_KEYS) fields[key] = details[key] ?? ''
  for (const key of NUMBER_KEYS) fields[key] = oneDecimal(details[key])
  for (const key of WORE_KEYS) fields[key] = details[key] === true
  fields.dive_types = details.dive_types ?? []

  return fields
}
