import type { Dive, LatLng } from './api'
import { divePosition } from './components/DiveSiteMap'
import { diveStart } from './format'

// "8.6533, 97.6452": four decimal places, about 10 m, plenty for a dive site
export function formatCoordinates(position: LatLng): string {
  return `${position.lat.toFixed(4)}, ${position.lng.toFixed(4)}`
}

// Reads coordinates typed or pasted in, ex. "8.6533, 97.6452" or "8.6533 97.6452" (the way Google Maps copies them).
// null if it isn't two numbers, or they're off the map
export function parseCoordinates(text: string): LatLng | null {

  // Two parts, neither empty: "8.6533," would otherwise read as 8.6533, 0
  const parts = text.trim().split(/[\s,]+/)
  if (parts.length !== 2 || parts.includes('')) return null

  const [lat, lng] = parts.map(Number)
  if (!Number.isFinite(lat) || !Number.isFinite(lng)) return null
  if (lat < -90 || lat > 90 || lng < -180 || lng > 180) return null

  return { lat, lng }
}

// The dive closest in time to this one that has a position, within 12 hours, ex. the dive before on the same boat.
// null if there's none
export function nearbyDiveWithPosition(dive: Dive, dives: Dive[]): Dive | null {

  const maxGapMs = 12 * 60 * 60 * 1000
  const time = (d: Dive) => new Date(diveStart(d)).getTime()

  let closest: Dive | null = null
  for (const other of dives) {
    if (other.id === dive.id || divePosition(other) === null) continue
    const gap = Math.abs(time(other) - time(dive))
    if (gap <= maxGapMs && (closest === null || gap < Math.abs(time(closest) - time(dive)))) closest = other
  }

  return closest
}
