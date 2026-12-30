import { useState, type ReactElement } from 'react'
import { photoURL } from '../api'
import { coverUrls, hasDrawing } from './tripCovers'

// A trip's cover picture. cover is the picture the user picked (Trip.cover_id): one of their photos, or a sketch (a
// water background with a scene on top, tripCovers.ts). null, or a picture that can't be shown (ex. a sketch that was
// removed, or a photo that's gone), gets a sketch picked from the trip's ID
export default function TripCover({ id, cover }: { id: string, cover: string | null }): ReactElement {

  // The photo that didn't load, so the sketch shows instead
  const [broken, setBroken] = useState<string | null>(null)

  // Not a sketch: one of the user's photos
  if (cover && !hasDrawing(cover) && broken !== cover) {
    // Lazy: the cover picker shows every photo in the trip, most scrolled out of view
    return <img className="trip-cover" src={photoURL(cover, 'thumb')} alt="" loading="lazy" onError={() => setBroken(cover)} />
  }

  const { water, scene } = coverUrls(id, cover)

  return (
    <svg className="trip-cover" viewBox="0 0 200 100" preserveAspectRatio="xMidYMid slice" aria-hidden="true">
      <image href={water} width="200" height="100" preserveAspectRatio="none" />
      <image href={scene} width="200" height="100" />
    </svg>
  )
}
