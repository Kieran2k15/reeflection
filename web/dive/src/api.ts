// Wrapper for go API

// API_URL is empty when running locally - Vite handles forwarding
// Production builds read it from .env.production (https://api.rktube.io)
export const API_URL = import.meta.env.VITE_API_URL ?? ''

// fetch for API calls: adds the API address, and attaches the sign-in cookie.
// Browsers only send cookies to another site when asked to (credentials: 'include').
export function apiFetch(path: string, init?: RequestInit) {
  return fetch(API_URL + path, { ...init, credentials: 'include' })
}

//
// Types, matching the Go JSON (api/internal/dive/parse.go and handler.go)
//

// GET /auth/me
export type User = {
  rktube_id: string
  email: string
  name: string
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

// GET /dive/dives
// GET /dive/dives/:id
export type Dive = {
  id: string
  start_time: string // ISO 8601, UTC
  duration_seconds: number
  max_depth_m: number
  min_temp_c: number | null
  format: string
  filename: string
  samples?: Sample[]
}

// POST /dive/upload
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

// All dives, newest first
// These are returned sorted by the API
export async function listDives(): Promise<Dive[]> {
  const res = await apiFetch('/dive/dives')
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

// Deletes one of your dives (DELETE /dive/dives/:id)
export async function deleteDive(id: string): Promise<void> {
  const res = await apiFetch(`/dive/dives/${encodeURIComponent(id)}`, { method: 'DELETE' })
  if (!res.ok) throw await failure(res)
}

// multipart/form-data upload
// ex. curl -b "$COOKIE" https://api.rktube.io/dive/upload -F "files=@dive.fit" -F "files=@dive.uddf"
export async function uploadFiles(files: File[]): Promise<UploadResult[]> {

  const form = new FormData()

  for (const f of files) {
    form.append('files', f)
  }

  const res = await apiFetch('/dive/upload', { method: 'POST', body: form })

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
