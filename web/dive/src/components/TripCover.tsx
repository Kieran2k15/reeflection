import { type ReactElement } from 'react'
import { coverUrls } from '../tripCovers'

// A trip's cover picture: a water background with a scene on top (tripCovers.ts).
// cover is the picture the user picked (Trip.cover_id), or null for one picked from the trip's ID
export default function TripCover({ id, cover }: { id: string, cover: string | null }): ReactElement {

  const { water, scene } = coverUrls(id, cover)

  return (
    <svg className="trip-cover" viewBox="0 0 200 100" preserveAspectRatio="xMidYMid slice" aria-hidden="true">
      <image href={water} width="200" height="100" preserveAspectRatio="none" />
      <image href={scene} width="200" height="100" />
    </svg>
  )
}
