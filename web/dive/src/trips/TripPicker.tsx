import { useCallback, useEffect, useRef, useState, type MouseEvent, type ReactElement, type RefObject } from 'react'
import { Link } from 'react-router'
import { createTrip, getTrips, type Trip } from '../api'
import { PencilIcon } from '../shared/InlineEdit'
import TripMenu from './TripMenu'

// Picks a trip for one dive or several, with TripMenu.
// value: the dive's trip ID, null for none. Shows the trip's name with a pencil, like InlineEdit; the pencil opens the menu.
// Leave value out for a button with prompt instead, ex. "Add 3 to trip…", for the checked dives
// onPick: gets the chosen trip ID, "" for no trip. A new trip is created first, then picked
// readOnly: just the trip's name, linking to its dives (ex. the demo)
// disabled: the button can't open the menu, ex. while the checked dives are being removed from their trip
export default function TripPicker({ value, prompt, readOnly = false, disabled = false, onPick }: {
  value?: string | null
  prompt?: string
  readOnly?: boolean
  disabled?: boolean
  onPick: (tripId: string) => Promise<void>
}): ReactElement | null {

  // null = still loading
  const [trips, setTrips] = useState<Trip[] | null>(null)

  // The menu is open
  const [editing, setEditing] = useState(false)

  // Saving, and what went wrong
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  // Counts the trips requests, so only the newest one's answer is used.
  // ex. a slow first load mustn't replace a refreshed list that has a trip just created
  const latestRequest = useRef(0)

  // A trips request is still waiting for its answer
  const loading = useRef(false)

  // Reads the trips. The first load shows a failure; a refresh keeps the list from before
  function loadTrips(refresh: boolean): void {
    const request = ++latestRequest.current
    loading.current = true
    getTrips()
      .then((list) => {
        if (request !== latestRequest.current) return
        loading.current = false
        setTrips(list)
      })
      .catch((err) => {
        if (request !== latestRequest.current) return
        loading.current = false
        if (!refresh) setError(err.message)
      })
  }

  useEffect(() => loadTrips(false), [])

  // Reads the trips again after a dive moves, so their dates and dive counts are up to date next time the menu opens
  function refreshTrips(): void {
    loadTrips(true)
  }

  // Runs onPick, closing the menu once it worked. A failure stays in the menu with the error
  async function pick(tripId: string): Promise<void> {

    setBusy(true)
    setError('')

    try {
      await onPick(tripId)
      setEditing(false)
      refreshTrips()
    } catch (err) {
      setError(`Couldn't save: ${(err as Error).message}`)
    } finally {
      setBusy(false)
    }
  }

  // Creates the trip, adds it to the list, then picks it
  async function saveNewTrip(newName: string): Promise<void> {

    const trimmed = newName.trim()
    if (!trimmed || busy) return

    setBusy(true)
    setError('')

    try {
      const trip = await createTrip(trimmed)
      setTrips((current) => [trip, ...(current ?? [])])

      // The trip exists now, even if the pick below fails. Reading the trips again also stops
      // a slow first load from replacing this list without it
      refreshTrips()

      // Closed only once the pick worked, so a failure shows in the menu
      await onPick(trip.id)
      setEditing(false)
      refreshTrips()
    } catch (err) {
      setError(`Couldn't save: ${(err as Error).message}`)
    } finally {
      setBusy(false)
    }
  }

  // The pencil or button that opens the menu, for focus to go back to after Escape
  const trigger = useRef<HTMLButtonElement>(null)

  // Closes the menu, clearing any error it showed. Stable, since TripMenu's click-outside listener depends on it.
  // returnFocus: Escape was pressed in the menu, so keyboard users carry on from the button
  const closeMenu = useCallback((returnFocus = false): void => {
    setEditing(false)
    setError('')
    if (returnFocus) trigger.current?.focus()
  }, [])

  // Opens the menu. If the trips never loaded (ex. the first load failed), tries again
  function openMenu(): void {
    setEditing(true)
    if (trips === null && !loading.current) loadTrips(false)
  }

  // The pencil or button opens and closes the menu. Its mousedown mustn't reach the menu's click-outside
  // listener, or a click to close would close it and then open it again
  function toggleProps(label: string): {
    ref: RefObject<HTMLButtonElement | null>
    onMouseDown: (event: MouseEvent) => void
    onClick: () => void
    disabled: boolean
    'aria-expanded': boolean
    'aria-label'?: string
  } {
    return {
      ref: trigger,
      onMouseDown: (event) => event.stopPropagation(),
      onClick: () => (editing ? closeMenu() : openMenu()),
      disabled,
      'aria-expanded': editing,
      'aria-label': label,
    }
  }

  const menu = editing && (
    <TripMenu
      trips={trips}
      currentId={value ?? null}
      // Only for one dive's trip. The checked dives have Remove from trip as its own button on a trip's page
      canRemove={Boolean(value)}
      busy={busy}
      error={error}
      onPick={pick}
      onCreate={saveNewTrip}
      onClose={closeMenu}
    />
  )

  // The current trip, for its name and link
  const current = trips?.find((trip) => trip.id === value) ?? null

  // The dive's trip as a link, or "Add to a trip" if it's in none.
  // A dive in a trip never shows "Add to a trip": while the names load it shows "…", and if they fail, says so
  function tripName(): ReactElement {
    if (current) return <Link to={`/trips/${current.id}`}>{current.name}</Link>
    if (!value) return <span className="unnamed">Add to a trip</span>
    return <span className="muted">{trips === null && error ? "Couldn't load the trip" : '…'}</span>
  }

  // CASE: read-only, just the name
  if (readOnly) {
    return value ? tripName() : null
  }

  // CASE: the checked dives: a button with the prompt, opening the menu under it
  if (prompt !== undefined) {
    return (
      <span className="trip-picker-inline">
        <button type="button" className="button button-secondary button-small" {...toggleProps(prompt)}>{prompt}</button>
        {menu}
      </span>
    )
  }

  // CASE: a dive's trip: its name linking to its dives, or "Add to a trip", and a pencil that opens the menu under it
  return (
    <span className="inline-edit trip-picker-inline">
      {tripName()}
      <button type="button" className="inline-edit-button" title="Change trip" {...toggleProps('Change trip')}>
        <PencilIcon />
      </button>
      {menu}
    </span>
  )
}
