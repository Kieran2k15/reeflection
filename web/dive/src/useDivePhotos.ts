import { useCallback, useEffect, useRef, useState } from 'react'
import { getDivePhotos, type Photo } from './api'

// A dive's photos, for its Overview panel and Photos tab. photos is null until they load (error says why, if they don't).
// reload reads them again (ex. after uploading), remove takes one away (after deleting it)
export function useDivePhotos(diveId: string | undefined) {

  const [photos, setPhotos] = useState<Photo[] | null>(null)
  const [error, setError] = useState('')

  // Bumped to read them again
  const [version, setVersion] = useState(0)

  // The dive the photos showing are for
  const shownFor = useRef(diveId)

  useEffect(() => {
    if (!diveId) return

    // Another dive: don't keep showing the previous one's photos, or its error, while these load. Read again for the
    // same dive (ex. after an upload), the photos stay until the new list comes
    if (shownFor.current !== diveId) {
      shownFor.current = diveId
      setPhotos(null)
      setError('')
    }

    // Ignore a late answer for a previous dive
    let current = true

    getDivePhotos(diveId)
      .then((list) => { if (current) { setPhotos(list); setError('') } })
      .catch((err) => { if (current) setError(err.message) })

    return () => { current = false }
  }, [diveId, version])

  const reload = useCallback(() => setVersion((v) => v + 1), [])
  const remove = useCallback((id: string) => setPhotos((list) => list?.filter((p) => p.id !== id) ?? null), [])

  return { photos, error, reload, remove }
}
