import { useEffect } from 'react'
import { Link, useNavigate } from 'react-router'

// Older and newer links for the dive page, also on the ← and → keys.
// ids: every dive, oldest first (null = not loaded yet)
export default function DiveNav({ diveId, ids }: { diveId: string; ids: string[] | null }) {

  const navigate = useNavigate()

  const index = ids?.indexOf(diveId) ?? -1
  const older = ids && index > 0 ? ids[index - 1] : null
  const newer = ids && index >= 0 && index < ids.length - 1 ? ids[index + 1] : null

  // Arrow keys, unless typing somewhere (ex. the notes) or holding a modifier (ex. ⌘← is browser Back)
  useEffect(() => {

    function handleKey(event: KeyboardEvent) {

      const target = event.target as HTMLElement
      if (target.closest('input, textarea, select, [contenteditable="true"]')) return
      if (event.metaKey || event.ctrlKey || event.altKey || event.shiftKey) return

      if (event.key === 'ArrowLeft' && older) navigate(`/dives/${older}`)
      if (event.key === 'ArrowRight' && newer) navigate(`/dives/${newer}`)
    }

    document.addEventListener('keydown', handleKey)
    return () => document.removeEventListener('keydown', handleKey)
  }, [older, newer, navigate])

  // Not in the list (ex. it failed to load)
  if (!ids || index < 0) return null

  return (
    <>
      <nav className="dive-nav" aria-label="Older and newer dives">
        {older ? <Link to={`/dives/${older}`} title="Older dive (←)">‹ Older</Link> : <span className="muted">‹ Older</span>}
        <span className="muted">{index + 1} of {ids.length}</span>
        {newer ? <Link to={`/dives/${newer}`} title="Newer dive (→)">Newer ›</Link> : <span className="muted">Newer ›</span>}
      </nav>

      {/* Big arrows to navigate through dive log*/}
      {older && <SideArrow to={`/dives/${older}`} side="left" title="Older dive (←)" />}
      {newer && <SideArrow to={`/dives/${newer}`} side="right" title="Newer dive (→)" />}
    </>
  )
}

function SideArrow({ to, side, title }: { to: string; side: 'left' | 'right'; title: string }) {
  return (
    <Link to={to} className={`dive-side-arrow ${side}`} title={title} aria-label={title}>
      <svg viewBox="0 0 24 24" aria-hidden="true"><path d={side === 'left' ? 'm15 18-6-6 6-6' : 'm9 18 6-6-6-6'} /></svg>
    </Link>
  )
}
