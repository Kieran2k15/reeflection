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
// The start position, or the end if there was no GPS fix at the start
// null when the dive has neither
export function divePosition(d: Dive): { lat: number; lng: number } | null {

  if (d.start_latitude !== null && d.start_longitude !== null) {
    return { lat: d.start_latitude, lng: d.start_longitude }
  }

  if (d.end_latitude !== null && d.end_longitude !== null) {
    return { lat: d.end_latitude, lng: d.end_longitude }
  }

  return null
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
        colorScheme={ColorScheme.FOLLOW_SYSTEM}
        gestureHandling="cooperative"
        disableDefaultUI
        zoomControl
      >
        <FitToDives dives={located} />

        {sites.map((site) => (
          <AdvancedMarker
            key={site.key}
            position={site.position}
            title={singleDive ? 'Dive start' : `${site.dives.length} ${site.dives.length === 1 ? 'dive' : 'dives'}`}
            onClick={singleDive ? undefined : () => setSelected(site)}
          >
            {singleDive ? <Pin /> : <Pin glyph={String(site.dives.length)} glyphColor="#fff" />}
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

// Adjusts the zoom of the map to fit every dive in the list
function FitToDives({ dives }: { dives: Dive[] }): null {

  const map = useMap()

  useEffect(() => {

    if (!map) return

    const positions = dives.map((d) => divePosition(d)!)
    const lats = positions.map((p) => p.lat)
    const lngs = positions.map((p) => p.lng)
    const north = Math.max(...lats), south = Math.min(...lats)
    const east = Math.max(...lngs), west = Math.min(...lngs)

    // About 5 km across
    if (north - south < 0.05 && east - west < 0.05) {
      map.setCenter({ lat: (north + south) / 2, lng: (east + west) / 2 })
      map.setZoom(SITE_ZOOM)
      return
    }

    map.fitBounds({ north, south, east, west }, 40)

  }, [map, dives.length])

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
