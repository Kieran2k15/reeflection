import { useEffect, useRef, useState, type KeyboardEvent, type ReactElement } from 'react'
import { type Trip } from '../api'
import TripLabel from './TripLabel'

// One row in the menu: a trip, "Create …" for a name that isn't a trip yet, or taking the dive out of its trip
type Item =
  | { kind: 'trip', trip: Trip }
  | { kind: 'create', name: string }
  | { kind: 'remove' }

// The menu for changing a dive's trip, under its trip name: a search box, the trips with their covers and dates,
// "Create …" for a new name, and "Remove from trip". Arrow keys and Enter pick, Escape or clicking outside closes
export default function TripMenu({ trips, currentId, canRemove, busy, error, onPick, onCreate, onClose }: {
  trips: Trip[] | null // null = still loading
  currentId: string | null // ticked in the list
  canRemove: boolean // offer "Remove from trip", ex. the dive is in a trip
  busy: boolean
  error: string
  onPick: (tripId: string) => void // "" takes the dive out of its trip
  onCreate: (name: string) => void
  onClose: (returnFocus: boolean) => void // true for Escape, so focus goes back to the button that opened the menu
}): ReactElement {

  const [query, setQuery] = useState('')

  // The highlighted row, for the arrow keys
  const [active, setActive] = useState(0)

  // Closes on a click anywhere outside the menu
  const menu = useRef<HTMLDivElement>(null)
  useEffect(() => {
    function closeOutside(event: MouseEvent): void {
      if (menu.current && !menu.current.contains(event.target as Node)) onClose(false)
    }
    document.addEventListener('mousedown', closeOutside)
    return () => document.removeEventListener('mousedown', closeOutside)
  }, [onClose])

  // The rows: trips matching the search, then "Create" for anything typed, then "Remove".
  // A name that's already a trip can be created again ("Create another"), ex. two trips to the same place
  const typed = query.trim()
  const matches = (trips ?? []).filter((trip) => trip.name.toLowerCase().includes(typed.toLowerCase()))
  const exact = matches.some((trip) => trip.name.toLowerCase() === typed.toLowerCase())
  const items: Item[] = [
    ...matches.map((trip): Item => ({ kind: 'trip', trip })),
    ...(typed ? [{ kind: 'create', name: typed } as Item] : []),
    ...(canRemove && !typed ? [{ kind: 'remove' } as Item] : []),
  ]

  // The list scrolls, so keep the row the arrow keys moved to in view (focus stays in the search box)
  useEffect(() => {
    document.getElementById(`trip-menu-item-${active}`)?.scrollIntoView?.({ block: 'nearest' })
  }, [active])

  function choose(item: Item): void {
    if (busy) return
    if (item.kind === 'trip') onPick(item.trip.id)
    if (item.kind === 'create') onCreate(item.name)
    if (item.kind === 'remove') onPick('')
  }

  function handleKey(event: KeyboardEvent): void {
    if (event.key === 'ArrowDown') {
      event.preventDefault()
      setActive((current) => Math.min(current + 1, items.length - 1))
    }
    if (event.key === 'ArrowUp') {
      event.preventDefault()
      setActive((current) => Math.max(current - 1, 0))
    }
    if (event.key === 'Enter' && items[active]) {
      event.preventDefault()
      choose(items[active])
    }
    if (event.key === 'Escape') {
      event.preventDefault() // only the menu: in a dialog (the photo viewer), Escape would close that too
      onClose(true)
    }
  }

  return (
    <div className={busy ? 'trip-menu busy' : 'trip-menu'} ref={menu}>
      <input
        className="trip-menu-search"
        autoFocus
        value={query}
        onChange={(e) => {
          setQuery(e.target.value)
          setActive(0)
        }}
        onKeyDown={handleKey}
        placeholder="Find or create a trip"
        maxLength={100}
        aria-label="Find or create a trip"
        role="combobox"
        aria-expanded="true"
        aria-controls="trip-menu-list"
        aria-activedescendant={items[active] ? `trip-menu-item-${active}` : undefined}
      />

      {trips === null && !error && <p className="trip-menu-note muted">Loading trips...</p>}
      {trips !== null && items.length === 0 && <p className="trip-menu-note muted">No trips yet. Type a name to create one</p>}

      {/* "Remove from trip" sits below the list (see there), so the list owns it for screen readers */}
      <ul
        className="trip-menu-list"
        id="trip-menu-list"
        role="listbox"
        aria-owns={items[items.length - 1]?.kind === 'remove' ? `trip-menu-item-${items.length - 1}` : undefined}
      >
        {items.map((item, index) => item.kind !== 'remove' && (
          <li
            key={item.kind === 'trip' ? item.trip.id : item.kind}
            id={`trip-menu-item-${index}`}
            role="option"
            aria-selected={item.kind === 'trip' && item.trip.id === currentId}
            className={`trip-menu-item trip-menu-${item.kind}${index === active ? ' active' : ''}`}
            onMouseEnter={() => setActive(index)}
            onClick={() => choose(item)}
          >
            {/* A trip: its cover, name, dates and dive count, ticked if it's the dive's trip */}
            {item.kind === 'trip' && (
              <>
                <TripLabel trip={item.trip} />
                {item.trip.id === currentId && <span className="trip-menu-check" aria-hidden="true">✓</span>}
              </>
            )}

            {item.kind === 'create' && <span>+ Create {exact ? 'another ' : ''}“{item.name}”</span>}
          </li>
        ))}
      </ul>

      {/* Below the list, so it stays in view when the list scrolls. Last for the arrow keys too */}
      {items[items.length - 1]?.kind === 'remove' && (
        <div
          id={`trip-menu-item-${items.length - 1}`}
          role="option"
          aria-selected={false}
          className={`trip-menu-item trip-menu-remove${active === items.length - 1 ? ' active' : ''}`}
          onMouseEnter={() => setActive(items.length - 1)}
          onClick={() => choose({ kind: 'remove' })}
        >
          Remove from trip
        </div>
      )}

      {error && <p className="trip-menu-note error">{error}</p>}
    </div>
  )
}
