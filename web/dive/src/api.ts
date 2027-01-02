// Wrapper for go API

// API_URL is empty when running locally - Vite handles forwarding
// Production builds read it from .env.production (https://api.reeflection.ai)
export const API_URL = import.meta.env.VITE_API_URL ?? ''

// fetch for API calls: adds the API address, and attaches the sign-in cookie.
// Browsers only send cookies to another site when asked to (credentials: 'include').
export function apiFetch(path: string, init?: RequestInit) {
  return fetch(API_URL + path, { ...init, credentials: 'include' })
}

//
// Types, matching the Go JSON (api/internal/dive/parse.go, dives.go and the other endpoint files)
//

// GET /auth/me
export type User = {
  rktube_id: string
  email: string
  name: string
  read_only?: boolean
}

// GET /dive/config
export type DiveConfig = {
  google_maps_javascript_api_key: string
}

// Dive sampes
export type Sample = {
  t: number // seconds since the start of the dive
  depth_m: number
  temp_c?: number
  ppo2_bar?: number
  ndl_s?: number
  tank_pressures?: { ref: string; pressure_bar: number }[]
}

// Highlights for the dive
export type DiveHighlight = {
  kind: 'safety_stop' | 'ascent' | 'descent' | 'deco'
  level: 'ok' | 'minor' | 'warn' | 'critical'
  start_s: number
  end_s: number
  start_depth_m: number
  end_depth_m: number
  max_rate_m_min?: number // ascent / descent only
}

// A highlight worth flagging on the dives list: anything worse than ok (DiveFlag in analysis.go)
export type DiveFlag = {
  kind: DiveHighlight['kind']
  level: 'minor' | 'warn' | 'critical'
  start_s: number
}

// Dive event from computer
export type DiveEvent = {
  kind:
    | 'safety_stop_started' | 'safety_stop_paused' | 'safety_stop_resumed' | 'safety_stop_complete'
    | 'approaching_ndl' | 'ndl_reached' | 'approaching_first_deco_stop' | 'deco_ceiling_broken' | 'deco_stop_cleared' | 'deco_complete'
    | 'ascent_critical'
    | 'po2_warning' | 'po2_critical_high' | 'po2_critical_low' | 'cns_warning' | 'cns_critical' | 'otu_warning' | 'otu_critical'
    | 'gas_switch_prompted' | 'time_alarm' | 'depth_alarm'
    | 'setpoint_auto_low' | 'setpoint_auto_high' | 'setpoint_manual_low' | 'setpoint_manual_high' | 'setpoint_auto_switch_ignored'
    | 'switched_to_open_circuit' | 'switched_to_closed_circuit' | 'diluent_po2_low'
  t: number
}

// Dive details: typed in or scanned, metric, null when unknown. Labels in diveChoices.ts
export type DiveDetails = {
  computer: string | null // ex. "Suunto Zoop Novo"
  boat: string | null // ex. "Spectre"
  dive_center: string | null
  entry: 'boat' | 'shore' | 'other' | null
  weather: 'sunny' | 'partly_cloudy' | 'cloudy' | 'rainy' | 'windy' | 'foggy' | null
  body_of_water: 'ocean' | 'lake' | 'quarry' | 'river' | 'other' | null
  air_temp_c: number | null
  surface_temp_c: number | null // water at the surface
  visibility: 'high' | 'average' | 'low' | null
  visibility_m: number | null // an estimate
  waves: 'none' | 'small' | 'medium' | 'large' | null
  current: 'none' | 'light' | 'medium' | 'strong' | null
  surge: 'none' | 'light' | 'medium' | 'strong' | null
  suit: '3mm' | '5mm' | '7mm' | 'shorty' | 'semi_dry' | 'dry_suit' | 'rash_guard' | 'none' | null
  hood: boolean | null
  gloves: boolean | null
  boots: boolean | null
  vest: boolean | null // under the suit, ex. sharkskin
  weight_kg: number | null // lead carried
  weighting: 'too_light' | 'good' | 'too_heavy' | null
  cylinder_material: 'steel' | 'aluminium' | 'other' | null
  cylinder_size: number | null // in cylinder_size_unit, ex. 11.1 (l) or 80 (cuft)
  cylinder_size_unit: 'l' | 'cuft' | null
  gas: 'air' | 'nitrox' | 'trimix' | 'rebreather' | null
  oxygen_percent: number | null // ex. 32 for EAN32. Nitrogen is the rest
  helium_percent: number | null
  start_pressure_bar: number | null
  end_pressure_bar: number | null
  dive_types: DiveType[] // [] for none
}

// The kinds of dive (diveChoices.ts has their words)
export type DiveType = 'reef' | 'wall' | 'wreck' | 'cave' | 'cavern' | 'mine' | 'ice' | 'kelp' | 'muck' | 'blue_water'
  | 'altitude' | 'pool' | 'drift' | 'night' | 'deep' | 'deco' | 'technical' | 'sidemount' | 'training' | 'photo'
  | 'scientific' | 'search_recovery' | 'spearfishing'

// GET /dive/dives
// GET /dive/dives/:id
export type Dive = DiveDetails & {
  id: string
  dive_date: string // local, ex. "2026-12-11"
  dive_time: string | null // local, ex. "11:49:00". null if not logged
  start_time_utc: string | null
  utc_offset_s: number | null
  duration_seconds: number
  surface_interval_s: number | null // since the previous dive, from the dive computer
  max_depth_m: number
  min_temp_c: number | null
  format: string
  filename: string
  water_type: string | null // the dive computer's setting: fresh, salt, en13319 or custom
  water_density: number | null // kg/m³, the number behind the setting
  start_latitude: number | null
  start_longitude: number | null
  end_latitude: number | null
  end_longitude: number | null
  site_name: string | null
  location: string | null
  dive_notes: string | null
  exclude_from_stats: boolean
  trip_id: string | null
  position: { latitude: number, longitude: number } | null // where the diver says it was (Details tab), null if not set. Wins over the file's GPS
  samples?: Sample[]
  highlights?: DiveHighlight[] // single dive only
  events?: DiveEvent[] // single dive only
  flags?: DiveFlag[] // dives list only
  photo_count?: number // dives list only, left out when it has none
}

// POST /dive/dives/upload
// returns once per file
export type UploadResult = {
  filename: string
  format: string
  size: number
  key?: string
  status: 'stored' | 'duplicate' | 'rejected'
  dives: number
  error?: string
}

// The dive that holds a record, and the record itself (metres, seconds or °C)
export type DiveRecord = {
  dive_id: string
  value: number
}

// GET /dive/summary (api/internal/dive/summary.go)
// Records are null when no dive qualifies, ex. no dive has a temperature
// Number of dives in one month ("2026-03")
export type MonthCount = {
  month: string
  dive_count: number
}

export type DiveSummary = {
  total_dives: number
  total_deco_dives: number
  salt_water_dives: number  // from the dive computer's water setting
  fresh_water_dives: number
  en13319_water_dives: number
  shortest_surface_interval: DiveRecord | null // seconds
  longest_surface_interval: DiveRecord | null  // seconds
  clean_dives: number       // no warn or critical flags
  stop_needed_dives: number // went deep enough to need a safety stop
  missed_stop_dives: number
  short_stop_dives: number
  fast_ascent_dives: number // fast or critical, not slightly fast
  countries: number
  regions: number
  trips: number // trips with at least one counted dive
  total_year_dives: number    // in the last 12 months
  total_counted_dives: number // longer than 20 minutes
  dives_by_month: MonthCount[]  // last 12 months, oldest first
  total_seconds: number
  average_max_depth_m: number
  average_duration_s: number
  deepest: DiveRecord | null
  longest: DiveRecord | null
  coldest: DiveRecord | null
  warmest: DiveRecord | null  // by each dive's coldest reading
  deep_dives_count: number    // 30 m or deeper
}

// Turns a failed response into an Error
// Using the API's {"error": "..."} if there is one
async function failure(res: Response): Promise<Error> {
  const body = await res.json().catch(() => null)
  return new Error(body?.error ?? `${res.status} ${res.statusText}`)
}

// Returns signed-in user, or null when signed out (the API answers 401)
export async function getMe(): Promise<User | null> {
  const res = await apiFetch('/auth/me')
  if (res.status === 401) return null
  if (!res.ok) throw await failure(res)
  return res.json()
}

export async function getDiveConfig(): Promise<DiveConfig | null> {
  const res = await apiFetch('/dive/config')
  if (res.status === 401) return null
  if (!res.ok) throw await failure(res)
  return res.json()
}

// All dives, newest first, or just one trip's dives
// These are returned sorted by the API
export async function listDives(tripId = ''): Promise<Dive[]> {
  const path = tripId ? `/dive/dives?trip=${encodeURIComponent(tripId)}` : '/dive/dives'
  const res = await apiFetch(path)
  if (!res.ok) throw await failure(res)
  return res.json()
}

// Gets a specific dive
// Returns null if it doesn't exist for this user
export async function getDive(id: string): Promise<Dive | null> {
  const res = await apiFetch(`/dive/dives/${encodeURIComponent(id)}`)
  if (res.status === 404) return null
  if (!res.ok) throw await failure(res)
  return res.json()
}

// Totals and records across all dives
export async function getSummary(): Promise<DiveSummary> {
  const res = await apiFetch('/dive/summary')
  if (!res.ok) throw await failure(res)
  return res.json()
}

// GET /dive/dives/:id/reflection
export type Reflection = {
  text: string
  model: string
  created_at: string
}

// Get a reflection for a particular dive
export async function getReflection(diveId: string): Promise<Reflection | null> {
  const res = await apiFetch(`/dive/dives/${encodeURIComponent(diveId)}/reflection`)
  if (res.status === 404) return null
  if (!res.ok) throw await failure(res)
  return res.json()
}

// On-demand creation of a refletion for a particular dive
export async function createReflection(diveId: string): Promise<Reflection> {
  const res = await apiFetch(`/dive/dives/${encodeURIComponent(diveId)}/reflection`, { method: 'POST' })
  if (!res.ok) throw await failure(res)
  return res.json()
}

// Get most recent dive
// Returns null if there are no dives stored
export async function getLatestDive(): Promise<Dive | null> {
  const res = await apiFetch('/dive/dives/latest')
  if (res.status === 404) return null
  if (!res.ok) throw await failure(res)
  return res.json()
}

// Deletes one of your dives (DELETE /dive/dives/:id)
export async function deleteDive(id: string): Promise<void> {
  const res = await apiFetch(`/dive/dives/${encodeURIComponent(id)}`, { method: 'DELETE' })
  if (!res.ok) throw await failure(res)
}

// User editable changes for a particular dive 
// PATCH /dive/dives/:id
// All fields optional
export type DiveChanges = {
  exclude_from_stats?: boolean
  site_name?: string
  location?: string
  dive_notes?: string
  trip_id?: string
  position?: { latitude?: number, longitude?: number } // {} clears the diver's position (setDivePosition)
  details?: Partial<DiveDetails> // every detail at once: one left out is cleared
  basics?: DiveBasics // manual or scanned dives only
}

// All at once: a missing temperature or water type is cleared
export type DiveBasics = {
  dive_date: string // ex. "2026-12-11"
  dive_time: string | null // ex. "11:49:00", null if not logged
  duration_seconds: number
  max_depth_m: number
  min_temp_c?: number
  water_type?: 'salt' | 'fresh'
}

// A dive entered by hand. dive_date, duration_seconds and max_depth_m are required
// POST /dive/dives/create
export type NewDive = Partial<DiveDetails> & DiveBasics & {
  site_name?: string
  location?: string
  dive_notes?: string
  position?: { latitude: number, longitude: number }
  logbook_scan_key?: string // scanned: the photo's key,
  logbook_scan_index?: number // and the dive's place on the page
}

// One dive read from a logbook page. null where it couldn't be read
export type ScannedDive = Partial<DiveDetails> & {
  date: string | null // "2026-12-11"
  time_in: string | null // "11:49", 24-hour
  max_depth_m: number | null
  dive_time_minutes: number | null
  min_temp_c: number | null
  water_type: 'salt' | 'fresh' | null
  site_name: string | null
  notes: string | null
  latitude: number | null // Claude's guess from the site name. Both or neither
  longitude: number | null
}

// saved_dive_ids lines up with dives: an ID if already saved from this photo
export type ScanResult = {
  logbook_scan_key: string
  dives: ScannedDive[]
  saved_dive_ids: (string | null)[]
}

// Reads a logbook page. Only the photo is saved
// POST /dive/dives/scan
export async function scanLogbook(photo: Blob): Promise<ScanResult> {
  const form = new FormData()
  form.append('photo', photo, 'page.jpg')
  const res = await apiFetch('/dive/dives/scan', { method: 'POST', body: form })
  if (!res.ok) throw await failure(res)
  return res.json()
}

// The photo of the logbook page a scanned dive was read from, or null if it has none
// GET /dive/dives/:id/logbook-scan
export async function getLogbookScan(id: string): Promise<Blob | null> {
  const res = await apiFetch(`/dive/dives/${encodeURIComponent(id)}/logbook-scan`)
  if (res.status === 404) return null
  if (!res.ok) throw await failure(res)
  return res.blob()
}

// Adds a dive entered by hand. Returns the new dive's ID
export async function createDive(dive: NewDive): Promise<string> {
  const res = await apiFetch('/dive/dives/create', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(dive),
  })
  if (!res.ok) throw await failure(res)
  const body: { id: string } = await res.json()
  return body.id
}

// Changes a dive
export async function updateDive(id: string, changes: DiveChanges): Promise<void> {
  const res = await apiFetch(`/dive/dives/${encodeURIComponent(id)}`, {
    method: 'PATCH',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(changes),
  })
  if (!res.ok) throw await failure(res)
}

// The API takes at most this many IDs per request (maxDeleteIDs in handler.go), for deleting or changing dives
const MAX_DELETE_IDS = 1000

// Batch changes to multiple dives
// PATCH /dive/dives {"ids": [...], "changes": {...}}
// Returns how many were changed. IDs that are gone are skipped by the API
// More than MAX_DELETE_IDS are sent as several requests
export async function batchUpdateDives(ids: string[], changes: DiveChanges): Promise<number> {

  let updated = 0

  for (let start = 0; start < ids.length; start += MAX_DELETE_IDS) {

    const res = await apiFetch('/dive/dives', {
      method: 'PATCH',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ ids: ids.slice(start, start + MAX_DELETE_IDS), changes }),
    })

    if (!res.ok) throw await failure(res)

    const body: { updated: number } = await res.json()
    updated += body.updated
  }

  return updated
}

// Deletes several of your dives (POST /dive/dives/delete {"ids": [...]})
// Returns how many were deleted. IDs that are already gone are skipped by the API, not an error.
// More than MAX_DELETE_IDS must be sent as several requests
export async function deleteDives(ids: string[]): Promise<number> {

  let deleted = 0

  for (let i = 0; i < ids.length; i += MAX_DELETE_IDS) {

    const res = await apiFetch('/dive/dives/delete', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ ids: ids.slice(i, i + MAX_DELETE_IDS) }),
    })

    if (!res.ok) throw await failure(res)

    const body: { deleted: number } = await res.json()
    deleted += body.deleted
  }

  return deleted
}

//
// Trip APIs (api/internal/dive/trips.go)
//

// GET /dive/trips
// GET /dive/trips/:id
export type Trip = {
  id: string
  name: string
  cover_id: string | null // the cover picture picked (a Picture's ID), or null for the default
  first_dive: string | null // its first dive's date, ex. "2026-12-11"
  last_dive: string | null
  dive_count: number
  photo_count: number // its own photos and its dives'
}

// Gets a list of the user's trips, newest is first
export async function getTrips(): Promise<Trip[]> {
  const res = await apiFetch('/dive/trips')
  if (!res.ok) throw await failure(res)
  return res.json()
}

// Gets a specific trip, identified by its ID
export async function getTrip(id: string): Promise<Trip | null> {
  const res = await apiFetch(`/dive/trips/${encodeURIComponent(id)}`)
  if (res.status === 404) return null
  if (!res.ok) throw await failure(res)
  return res.json()
}

// Creates a trip with the given name, returns it with its new ID
export async function createTrip(name: string): Promise<Trip> {
  const res = await apiFetch('/dive/trips', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ name }),
  })
  if (!res.ok) throw await failure(res)
  return res.json()
}

// Renames a trip with the given ID to the new name
export async function renameTrip(id: string, name: string): Promise<void> {
  const res = await apiFetch(`/dive/trips/${encodeURIComponent(id)}`, {
    method: 'PATCH',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ name }),
  })
  if (!res.ok) throw await failure(res)
}

// Sets a trip's cover picture by its ID. null goes back to the default, picked from the trip's ID
export async function setTripCover(id: string, pictureId: string | null): Promise<void> {
  const res = await apiFetch(`/dive/trips/${encodeURIComponent(id)}`, {
    method: 'PATCH',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ cover_id: pictureId ?? '' }),
  })
  if (!res.ok) throw await failure(res)
}

//
// Picture APIs (api/internal/dive/pictures.go)
//

// A picture a trip can have as its cover: a built-in sketch (tripCovers.ts draws it by ID), or one of the user's photos
export type Picture = {
  id: string
}

// GET /dive/drawings
// The built-in drawings a trip's cover can be picked from
export async function getDrawings(): Promise<Picture[]> {
  const res = await apiFetch('/dive/drawings')
  if (!res.ok) throw await failure(res)
  return res.json()
}

// A photo the user uploaded (GET /dive/pictures). On a dive, in a trip (not from a dive), or neither
export type Photo = {
  id: string
  dive_id: string | null
  trip_id: string | null
  taken_at: string | null // the camera's clock, ex. "2026-12-16T19:01:12", from the photo's EXIF. null if it had none
  width: number | null // of the SD copy (at most 2048 px), for making room before it loads
  height: number | null
}

// Where photos are listed or uploaded to: a dive (its photos), or a trip (its own photos and its dives'). A photo
// uploaded to a trip is the trip's own, not from a dive (ex. the boat)
export type PhotoPlace = { diveId: string } | { tripId: string }

// What happened to an uploaded photo. duplicate: it was already uploaded, so it's the photo already there, which
// stays where it is (on its dive or trip, which may be another one)
export type UploadedPhoto = {
  id: string
  diveId: string | null
  tripId: string | null
  duplicate: boolean
}

// The most times an upload is tried when the server is busy (503), waiting as it says (Retry-After) in between
const UPLOAD_TRIES = 10

// GET /dive/pictures?dive_id= or ?trip_id=, or neither for all of them
// A dive's photos, or a trip's (its own and its dives'), in the order they were taken. With no place, every photo,
// newest first
export async function getPhotos(place?: PhotoPlace): Promise<Photo[]> {
  let query = ''
  if (place) {
    query = 'diveId' in place ? `?dive_id=${encodeURIComponent(place.diveId)}` : `?trip_id=${encodeURIComponent(place.tripId)}`
  }
  const res = await apiFetch(`/dive/pictures${query}`)
  if (!res.ok) throw await failure(res)
  return res.json()
}

// The address of a photo's HD copy, SD copy or thumbnail, for <img src> or a link. The browser sends the sign-in cookie with it
// (the API is on the same site), and keeps it: a photo's files never change
export function photoURL(id: string, size: 'hd' | 'sd' | 'thumb'): string {
  return `${API_URL}/dive/pictures/${encodeURIComponent(id)}/${size}`
}

// POST /dive/pictures, multipart: the photo, and its dive or trip in "metadata". The server shrinks it and reads its
// time. A busy server (503) is tried again after the wait it asks for. The same photo again is answered with a redirect
// to the one already there, which fetch follows: res.redirected
// With no place, the photo is on no dive or trip (the Photos page)
export async function uploadPhoto(file: File, place?: PhotoPlace): Promise<UploadedPhoto> {

  const metadata: { dive_id?: string, trip_id?: string } = !place ? {} : 'diveId' in place ? { dive_id: place.diveId } : { trip_id: place.tripId }

  for (let tries = 1; ; tries++) {

    const form = new FormData()
    form.append('metadata', JSON.stringify(metadata))
    form.append('photo', file)

    const res = await apiFetch('/dive/pictures', { method: 'POST', body: form })

    if (res.status === 503 && tries < UPLOAD_TRIES) {
      const seconds = Number(res.headers.get('Retry-After')) || 2
      await new Promise((resolve) => setTimeout(resolve, seconds * 1000))
      continue
    }

    if (!res.ok) throw await failure(res)

    // Already uploaded: the photo already there
    if (res.redirected) {
      const existing: Photo = await res.json()
      return { id: existing.id, diveId: existing.dive_id, tripId: existing.trip_id, duplicate: true }
    }

    const created: { id: string } = await res.json()
    return { id: created.id, diveId: metadata.dive_id ?? null, tripId: metadata.trip_id ?? null, duplicate: false }
  }
}

// Moves a photo (PATCH /dive/pictures/:id): onto a dive (its trip is the dive's), or onto a trip as the trip's own (off
// any dive). "" clears one. A photo is on a dive or a trip, so setting one clears the other. taken_at: when it was
// taken, a local time like "2026-12-16T19:01:12" ("" clears it). A field left out stays
export async function updatePhoto(id: string, changes: { dive_id?: string, trip_id?: string, taken_at?: string }): Promise<void> {
  const res = await apiFetch(`/dive/pictures/${encodeURIComponent(id)}`, {
    method: 'PATCH',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(changes),
  })
  if (!res.ok) throw await failure(res)
}

// A photo's HD copy, to save it. Read with fetch: the API is on another site, so a link can't download it
export async function getPhotoFile(id: string): Promise<Blob> {
  const res = await apiFetch(`/dive/pictures/${encodeURIComponent(id)}/hd`)
  if (!res.ok) throw await failure(res)
  return res.blob()
}

// Deletes one of the user's photos, and its files
export async function deletePhoto(id: string): Promise<void> {
  const res = await apiFetch(`/dive/pictures/${encodeURIComponent(id)}`, { method: 'DELETE' })
  if (!res.ok) throw await failure(res)
}

// Deletes a trip with the given ID. Its dives stay, just not in a trip
export async function deleteTrip(id: string): Promise<void> {
  const res = await apiFetch(`/dive/trips/${encodeURIComponent(id)}`, { method: 'DELETE' })
  if (!res.ok) throw await failure(res)
}

// multipart/form-data upload
// ex. curl -b "$COOKIE" https://api.reeflection.ai/dive/dives/upload -F "files=@dive.fit" -F "files=@dive.uddf"
export async function uploadFiles(files: File[]): Promise<UploadResult[]> {

  const form = new FormData()

  for (const f of files) {
    form.append('files', f)
  }

  const res = await apiFetch('/dive/dives/upload', { method: 'POST', body: form })

  if (!res.ok) throw await failure(res)
  
  return res.json()
}

// Signs in to the read-only demo account (POST /auth/demo), returns the demo user
export async function startDemo(): Promise<User> {
  const res = await apiFetch('/auth/demo', { method: 'POST' })
  if (!res.ok) throw await failure(res)
  return res.json()
}

// POST /dive/dives/reprocess
export type ReprocessResult = {
  files: number
  dives: number
  failed: number
}

// Reads all the signed-in user's uploaded files again with the latest parser and updates their dives
export async function reprocessDives(): Promise<ReprocessResult> {
  const res = await apiFetch('/dive/dives/reprocess', { method: 'POST' })
  if (!res.ok) throw await failure(res)
  return res.json()
}

// A point on the map, in degrees
export type LatLng = { lat: number, lng: number }

// Sets where the dive was (the file's own GPS is kept), or with null clears it, going back to the file's GPS (or none).
// A dive change: PATCH /dive/dives/:id {"position": {"latitude": …, "longitude": …}}, or {"position": {}} to clear it
export async function setDivePosition(id: string, position: LatLng | null): Promise<void> {
  await updateDive(id, { position: position ? { latitude: position.lat, longitude: position.lng } : {} })
}

// Reads the file one dive came from again with the latest parser, and updates its dives (any others from that file too)
// POST /dive/dives/:id/reprocess
export async function reprocessDive(id: string): Promise<ReprocessResult> {
  const res = await apiFetch(`/dive/dives/${encodeURIComponent(id)}/reprocess`, { method: 'POST' })
  if (!res.ok) throw await failure(res)
  return res.json()
}

// Throws if the API didn't sign us out (the cookie would still work)
export async function signOut() {
  const res = await apiFetch('/auth/logout', { method: 'POST' })
  if (!res.ok) throw await failure(res)
}

// Google sign-in starts on the API, which sends the browser back to returnTo afterwards
export function signInURL(returnTo: string) {
  return `${API_URL}/auth/google/login?return_to=${encodeURIComponent(returnTo)}`
}
