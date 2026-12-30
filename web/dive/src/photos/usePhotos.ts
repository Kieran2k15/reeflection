import { useCallback, useEffect, useRef, useState } from 'react'
import { getPhotos, type Photo, type PhotoPlace } from '../api'

// A dive's or trip's photos (a trip's own and its dives'), for its Overview panel and Photos tab, or with 'all' every
// photo (the Photos page). photos is null until they load (error says why, if they don't). reload reads them again
// (ex. after uploading), remove takes one away (after deleting it). No place (ex. no ID yet): nothing loads
export function usePhotos(place: PhotoPlace | 'all' | undefined) {

  // Which photos, as a string the effect below can compare
  const key = place && (place === 'all' ? 'all' : 'diveId' in place ? `dive:${place.diveId}` : `trip:${place.tripId}`)

  const [photos, setPhotos] = useState<Photo[] | null>(null)
  const [error, setError] = useState('')

  // Bumped to read them again
  const [version, setVersion] = useState(0)

  // The dive or trip the photos showing are for
  const shownFor = useRef(key)

  useEffect(() => {
    if (!place) return

    // Another dive or trip: don't keep showing the previous one's photos, or its error, while these load. Read again
    // for the same one (ex. after an upload), the photos stay until the new list comes
    if (shownFor.current !== key) {
      shownFor.current = key
      setPhotos(null)
      setError('')
    }

    // Ignore a late answer for a previous dive or trip
    let current = true

    getPhotos(place === 'all' ? undefined : place)
      .then((list) => { if (current) { setPhotos(list); setError('') } })
      .catch((err) => { if (current) setError(err.message) })

    return () => { current = false }
  }, [key, version]) // key, not place: place is a new object each render, key only changes with the dive or trip

  const reload = useCallback(() => setVersion((v) => v + 1), [])
  const remove = useCallback((id: string) => setPhotos((list) => list?.filter((p) => p.id !== id) ?? null), [])

  return { photos, error, reload, remove }
}
