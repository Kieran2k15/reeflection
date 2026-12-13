import { useEffect, useMemo, useState, type ReactElement } from 'react'
import { Link } from 'react-router'
import { AdvancedMarker, APIProvider, ColorScheme, InfoWindow, Map, Pin, useMap } from '@vis.gl/react-google-maps'
import type { Dive } from '../api'
import { formatDate, formatDepth } from '../format'
import './DiveSiteMap.css'

// Map ID from Google Cloud Console
const MAP_ID = 'b5f6b260d543f5033a2b5f57'

// Threshold for pin grouping in pixels
const PIN_RADIUS_PX = 20

// Kilometres per pixel at max zoomed out level
// Earth circumference = 40,075 km 
const KM_PER_PX_AT_ZOOM_0 = 40075 / 256

// Starting zoom while displaying a single dive site
const SITE_ZOOM = 12

// Starting zoom while displaying all dive sites
const WORLD_ZOOM = 2

// A pin, referencing one or more dives.
type Site = {
  key: string
  position: { lat: number; lng: number }
  dives: Dive[]
}

// Where to put a dive's pin
// The position the diver set, otherwise the start position, or the end if there was no GPS fix at the start
// null when the dive has none of them
export function divePosition(d: Dive): { lat: number; lng: number } | null {

  if (d.position) {
    return { lat: d.position.latitude, lng: d.position.longitude }
  }

  if (d.start_latitude !== null && d.start_longitude !== null) {
    return { lat: d.start_latitude, lng: d.start_longitude }
  }

  if (d.end_latitude !== null && d.end_longitude !== null) {
    return { lat: d.end_latitude, lng: d.end_longitude }
  }

  return null
}

// Whether the dive's position is the one the diver set, not the dive computer's GPS
export function positionSetByDiver(d: Dive): boolean {
  return d.position !== null
}

// Colours of a pin the diver placed, so it reads as approximate next to the computer's red ones
export const SET_BY_DIVER_PIN = { background: '#64748b', borderColor: '#475569', glyphColor: '#fff' }

// Pins for a single dive: entry and exit when there's a GPS fix at both.
// With only one of them, it's just an approximate dive site. The diver's own position replaces both
type DivePoint = {
  label: 'Entry' | 'Exit' | 'Dive site' | 'Set by you'
  position: { lat: number; lng: number }
}

function entryExitPoints(d: Dive): DivePoint[] {

  if (positionSetByDiver(d)) {
    return [{ label: 'Set by you', position: divePosition(d)! }]
  }

  const hasStart = d.start_latitude !== null && d.start_longitude !== null
  const hasEnd = d.end_latitude !== null && d.end_longitude !== null

  // Show both if both actually exist, which isn't always the case
  if (hasStart && hasEnd) {
    return [
      { label: 'Entry', position: { lat: d.start_latitude!, lng: d.start_longitude! } },
      { label: 'Exit', position: { lat: d.end_latitude!, lng: d.end_longitude! } },
    ]
  }

  // Only one of them if both don't exist
  const position = divePosition(d)
  return position ? [{ label: 'Dive site', position }] : []
}

export default function DiveSiteMap({ dives, mapsKey, className = '' }: {
  dives: Dive[]
  mapsKey: string
  className?: string
}): ReactElement | null {

  const [selected, setSelected] = useState<Site | null>(null)

  // Filter for dives with coordinates
  const located = dives.filter((d) => divePosition(d) !== null)

  // Current zoom level
  const [zoom, setZoom] = useState(located.length === 1 ? SITE_ZOOM : WORLD_ZOOM)

  // Recalculate the pin grouping when zoom level changes
  const sites = useMemo(() => groupBySite(located, PIN_RADIUS_PX * KM_PER_PX_AT_ZOOM_0 / 2 ** zoom), [dives, zoom])

  if (!mapsKey || sites.length === 0) return null

  const singleDive = dives.length === 1

  // Single dive: entry and exit pins. Several dives: one grouped pin per site
  const points = singleDive ? entryExitPoints(dives[0]) : []

  return (

    <APIProvider apiKey={mapsKey}>
      <Map
        className={`dive-map ${className}`}
        mapId={MAP_ID}
        defaultCenter={sites[0].position}
        defaultZoom={zoom}
        onZoomChanged={(e) => {
          setZoom(Math.round(e.detail.zoom))
          setSelected(null)
        }}
        // A click on the map, away from the pins, closes the dive list
        onClick={() => setSelected(null)}
        colorScheme={ColorScheme.FOLLOW_SYSTEM}
        gestureHandling="cooperative"
        disableDefaultUI
        zoomControl
      >
        {/* Zooms to fit the pins, then groups them for that zoom */}
        <FitToPoints points={singleDive ? points.map((p) => p.position) : located.map((d) => divePosition(d)!)} onFitted={setZoom} />

        {/* Single dive: entry (green) and exit (red) */}
        {singleDive && points.map((point) => (
          <AdvancedMarker key={point.label} position={point.position} title={point.label}>
            {point.label === 'Entry'
              ? <Pin background="#1e8e3e" borderColor="#137333" glyph="In" glyphColor="#fff" />
              : point.label === 'Exit'
                ? <Pin glyph="Out" glyphColor="#fff" />
                : point.label === 'Set by you'
                  ? <Pin {...SET_BY_DIVER_PIN} />
                  : <Pin />}
          </AdvancedMarker>
        ))}

        {/* Several dives: one pin per site, with the number of dives there. Grey when every dive there was placed by the diver */}
        {!singleDive && sites.map((site) => (
          <AdvancedMarker
            key={site.key}
            position={site.position}
            title={`${site.dives.length} ${site.dives.length === 1 ? 'dive' : 'dives'}`}
            onClick={() => setSelected(site)}
          >
            {site.dives.every(positionSetByDiver)
              ? <Pin {...SET_BY_DIVER_PIN} glyph={String(site.dives.length)} />
              : <Pin glyph={String(site.dives.length)} glyphColor="#fff" />}
          </AdvancedMarker>
        ))}

        {/* List of dives at the clicked pin */}
        {selected && (
          <InfoWindow position={selected.position} pixelOffset={[0, -38]} onCloseClick={() => setSelected(null)}>
            <ul className="dive-map-info">
              {selected.dives.map((d) => (
                <li key={d.id}>
                  <Link to={`/dives/${d.id}`}>{formatDate(d.start_time_local)}</Link> · {formatDepth(d.max_depth_m)}
                </li>
              ))}
            </ul>
          </InfoWindow>
        )}
      </Map>
    </APIProvider>
  )
}

// Adjusts the zoom of the map to fit every point (dive sites, or a dive's entry and exit), and again whenever they change.
// onFitted gets the zoom it ended up at, so the pins can be grouped for it. Exported for tests
export function FitToPoints({ points, onFitted }: {
  points: { lat: number; lng: number }[]
  onFitted: (zoom: number) => void
}): null {

  const map = useMap()

  // The points as text, so a change is noticed even when the count stays the same,
  // ex. a trip with one dive (its entry and exit) gets a second dive (two sites)
  const pointsKey = points.map((point) => `${point.lat},${point.lng}`).join(' ')

  useEffect(() => {

    if (!map || points.length === 0) return

    const lats = points.map((p) => p.lat)
    const lngs = points.map((p) => p.lng)
    const north = Math.max(...lats), south = Math.min(...lats)
    const east = Math.max(...lngs), west = Math.min(...lngs)

    // About 5 km across
    if (north - south < 0.05 && east - west < 0.05) {
      map.setCenter({ lat: (north + south) / 2, lng: (east + west) / 2 })
      map.setZoom(SITE_ZOOM)
      onFitted(SITE_ZOOM)
      return
    }

    map.fitBounds({ north, south, east, west }, 40)

    // fitBounds picks the zoom itself, and only knows it once the map has settled ("idle")
    const listener = map.addListener('idle', () => {
      listener.remove()
      const zoom = map.getZoom()
      if (zoom !== undefined) onFitted(Math.round(zoom))
    })

    return () => listener.remove()

  }, [map, pointsKey])

  return null
}

// Dive grouping based on zoom level
function groupBySite(dives: Dive[], radiusKm: number): Site[] {

  const sites: Site[] = []

  for (const d of dives) {

    const position = divePosition(d)
    if (!position) continue

    // Is there a site in this area yet?
    const site = sites.find((s) => distanceKm(s.position, position) <= radiusKm)
    if (!site) {
      sites.push({ key: d.id, position, dives: [d] })
      continue
    }

    // Move the pin to the average of its dives
    const n = site.dives.length
    site.position = {
      lat: (site.position.lat * n + position.lat) / (n + 1),
      lng: (site.position.lng * n + position.lng) / (n + 1),
    }
    site.dives.push(d)
  }

  return sites
}

// haversine formula implementation - Distance between two points on the earth's surface
function distanceKm(a: { lat: number; lng: number }, b: { lat: number; lng: number }): number {

  const toRad = (deg: number) => deg * Math.PI / 180
  const dLat = toRad(b.lat - a.lat)
  const dLng = toRad(b.lng - a.lng)
  const h = Math.sin(dLat / 2) ** 2 + Math.cos(toRad(a.lat)) * Math.cos(toRad(b.lat)) * Math.sin(dLng / 2) ** 2

  return 2 * 6371 * Math.asin(Math.sqrt(h))
}
