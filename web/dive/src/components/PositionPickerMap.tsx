import { AdvancedMarker, APIProvider, ColorScheme, Map, Pin, useMap } from '@vis.gl/react-google-maps'
import { useEffect, type ReactElement } from 'react'
import type { LatLng } from '../api'
import { SET_BY_DIVER_PIN } from './DiveSiteMap'

// The same map style as the other dive maps
const MAP_ID = 'reeflection'

// How far in to start: close enough to see the reef, or the whole world when there's nothing to show
const SITE_ZOOM = 13
const WORLD_ZOOM = 2

// A map to click on to place a dive. Shows the dive computer's position (red) for reference, and the picked one (grey).
// Starts on the picked point, the computer's, or near (ex. the dive before), in that order
export default function PositionPickerMap({ mapsKey, picked, computer, near, onPick }: {
  mapsKey: string
  picked: LatLng | null
  computer: LatLng | null // the file's GPS, if it has any
  near: LatLng | null // somewhere to start, ex. the dive before's position
  onPick: (position: LatLng) => void
}): ReactElement {

  const start = picked ?? computer ?? near

  return (
    <APIProvider apiKey={mapsKey}>
      <Map
        className="dive-map position-picker-map"
        mapId={MAP_ID}
        defaultCenter={start ?? { lat: 0, lng: 0 }}
        defaultZoom={start ? SITE_ZOOM : WORLD_ZOOM}
        onClick={(event) => {
          const position = event.detail.latLng
          if (position) onPick({ lat: position.lat, lng: position.lng })
        }}
        colorScheme={ColorScheme.FOLLOW_SYSTEM}
        gestureHandling="cooperative"
        disableDefaultUI
        zoomControl
        draggableCursor="crosshair"
      >
        {computer && (
          <AdvancedMarker position={computer} title="Dive computer's GPS">
            <Pin />
          </AdvancedMarker>
        )}
        {picked && (
          <AdvancedMarker position={picked} title="Set by you">
            <Pin {...SET_BY_DIVER_PIN} />
          </AdvancedMarker>
        )}
        <ShowPicked picked={picked} />
      </Map>
    </APIProvider>
  )
}

// Moves the map to the picked point when it's off screen, ex. after "Same spot as" or typing coordinates
function ShowPicked({ picked }: { picked: LatLng | null }): null {

  const map = useMap()
  const lat = picked?.lat
  const lng = picked?.lng

  useEffect(() => {

    if (!map || lat === undefined || lng === undefined) return
    if (map.getBounds()?.contains({ lat, lng })) return

    map.setCenter({ lat, lng })
    if ((map.getZoom() ?? 0) < SITE_ZOOM) map.setZoom(SITE_ZOOM)
  }, [map, lat, lng])

  return null
}
