import { useEffect, useRef, useState, type CSSProperties, type MouseEvent, type ReactElement } from 'react'
import { useDismiss } from '../shared/useDismiss'

// Widest the notes box gets, and how close it can come to the window's edge
const POPOVER_WIDTH = 280
const EDGE_GAP = 8

// A note icon for a dive with notes. Clicking it shows them in a small box, clicking away or Escape hides it
export default function NotesButton({ notes }: { notes: string }): ReactElement {

  // Where the box sits, null = hidden. It's fixed to the window so the table's scroll box can't cut it off
  const [position, setPosition] = useState<CSSProperties | null>(null)
  const ref = useRef<HTMLSpanElement>(null)

  const close = () => setPosition(null)
  useDismiss(ref, position !== null, close)

  // A fixed box would stay put while the row moves, so close it instead
  useEffect(() => {
    if (!position) return
    window.addEventListener('scroll', close, true)
    window.addEventListener('resize', close)
    return () => {
      window.removeEventListener('scroll', close, true)
      window.removeEventListener('resize', close)
    }
  }, [position])

  function toggle(event: MouseEvent<HTMLButtonElement>) {

    if (position) {
      close()
      return
    }

    // Under the icon, or above it near the bottom of the window. Kept inside the window sideways
    const icon = event.currentTarget.getBoundingClientRect()
    const left = Math.max(EDGE_GAP, Math.min(icon.left, window.innerWidth - POPOVER_WIDTH - EDGE_GAP))
    const roomBelow = window.innerHeight - icon.bottom
    setPosition(roomBelow > 200
      ? { left, top: icon.bottom + 6 }
      : { left, bottom: window.innerHeight - icon.top + 6 })
  }

  return (
    <span ref={ref} className="notes-button">
      <button type="button" className="notes-icon" onClick={toggle} aria-expanded={position !== null} aria-label="Show notes" title="Notes">
        {/* Sticky note, from Lucide's sticky-note icon (ISC licence) */}
        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
          <path d="M16 3H5a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2V8Z" />
          <path d="M15 3v4a2 2 0 0 0 2 2h4" />
        </svg>
      </button>
      {position && <div className="notes-popover" style={{ ...position, maxWidth: POPOVER_WIDTH }} role="dialog" aria-label="Dive notes">{notes}</div>}
    </span>
  )
}
