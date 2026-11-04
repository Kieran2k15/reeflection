import type { ReactElement } from 'react'
import { AdvancedMarker, APIProvider, ColorScheme, Map } from '@vis.gl/react-google-maps'
import './DiveSiteMap.css'

// Google's test map ID, which advanced markers need.
// TODO: make our own in Google Cloud Console (Map Management) before relying on it
const MAP_ID = 'DEMO_MAP_ID'

// Starting zoom: the dive site and the coastline around it
const SITE_ZOOM = 12

// A small map with a pin where the dive started.
// Shows nothing without a key (e.g. running locally) or without coordinates (pool dives, logs without GPS)
export default function DiveSiteMap({ latitude, longitude, mapsKey }: {
  latitude: number | null
  longitude: number | null
  mapsKey: string
}): ReactElement | null {

  if (!mapsKey || latitude === null || longitude === null) return null

  const position = { lat: latitude, lng: longitude }

  return (
    <APIProvider apiKey={mapsKey}>
      <Map
        className="dive-site-map"
        mapId={MAP_ID}
        defaultCenter={position}
        defaultZoom={SITE_ZOOM}
        colorScheme={ColorScheme.FOLLOW_SYSTEM}
        gestureHandling="cooperative"
        disableDefaultUI
        zoomControl
      >
        <AdvancedMarker position={position} title="Dive start" />
      </Map>
    </APIProvider>
  )
}
