import { useEffect, useState, type ReactElement } from 'react'
import { getLogbookScan } from '../api'

// The logbook page a scanned dive was read from. Opens full size when clicked
export default function LogbookScan({ diveId }: { diveId: string }): ReactElement | null {

  // The photo's address in memory, '' while loading, null if there's none or it couldn't load
  const [url, setUrl] = useState<string | null>('')

  useEffect(() => {

    // Ignore a late answer for a previous dive
    let current = true
    let made = ''

    getLogbookScan(diveId)
      .then((photo) => {
        if (!current) return
        made = photo ? URL.createObjectURL(photo) : ''
        setUrl(photo ? made : null)
      })
      .catch(() => { if (current) setUrl(null) })

    // Leaving the dive: free the photo's memory
    return () => {
      current = false
      if (made) URL.revokeObjectURL(made)
    }
  }, [diveId])

  if (url === null) return null

  return (
    <section className="panel logbook-scan-panel">
      <h2>Logbook page</h2>
      {url === ''
        ? <p className="muted">Loading the photo...</p>
        : (
          <a className="logbook-scan-link" href={url} target="_blank" rel="noreferrer">
            <img className="logbook-scan" src={url} alt="The logbook page this dive was read from (opens full size)" />
            {/* Expand arrows in the corner: it opens full size */}
            <span className="logbook-scan-expand" aria-hidden="true">
              <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                <path d="M15 3h6v6M9 21H3v-6M21 3l-7 7M3 21l7-7" />
              </svg>
            </span>
          </a>
        )}
    </section>
  )
}
