import { useEffect, useRef, useState } from 'react'
import { listDives, updateDive, type Dive, type DiveChanges } from './api'

// A list of dives (all of them, or one trip's), with the checked dives and in-place name edits.
// Shared by the Dives page and a trip's page
export function useDiveList(tripId = ''): {
  dives: Dive[] | null
  error: string
  selected: Set<string>
  toggleOne: (id: string) => void
  toggleAll: () => void
  saveName: (dive: Dive, changes: DiveChanges) => Promise<void>
  reload: () => Promise<void>
} {

  // Array of Dive type, stores retrieved dives
  // null = still loading
  const [dives, setDives] = useState<Dive[] | null>(null)
  const [error, setError] = useState('')

  // IDs of the checked dives. A Set, so checking/unchecking and "is this one checked" are quick
  // React only re-renders when state is a new object, so every change makes a new Set
  const [selected, setSelected] = useState<Set<string>>(new Set())

  // The trip the list is for now. A reload checks it's still the same trip before showing what it got
  const currentTrip = useRef(tripId)

  // Load the dives again when going to a different trip
  useEffect(() => {

    currentTrip.current = tripId

    setDives(null)
    setError('')
    setSelected(new Set())

    // Stops a slow answer for the previous page overwriting this one
    let ignore = false

    listDives(tripId)
      .then((list) => { if (!ignore) setDives(list) })
      .catch((err) => { if (!ignore) setError(err.message) })

    return () => { ignore = true }
  }, [tripId])

  // Checkbox per row in table
  function toggleOne(id: string): void {
    setSelected((current) => {
      const next = new Set(current)
      if (next.has(id)) next.delete(id)
      else next.add(id)
      return next
    })
  }

  // Select all checkbox: check every dive, or uncheck them all if they're all checked already
  function toggleAll(): void {
    if (!dives) return
    setSelected(selected.size === dives.length ? new Set() : new Set(dives.map((d) => d.id)))
  }

  // Saves a site name or location typed into the table, then shows it in the row
  async function saveName(dive: Dive, changes: DiveChanges): Promise<void> {
    await updateDive(dive.id, changes)
    const trimmed = (value: string | undefined, before: string | null) => (value === undefined ? before : value.trim() || null)
    setDives((list) => list?.map((d) => d.id !== dive.id ? d : {
      ...d,
      site_name: trimmed(changes.site_name, d.site_name),
      location: trimmed(changes.location, d.location),
    }) ?? null)
  }

  // Loads the list again, ex. after the checked dives were deleted or moved to another trip.
  // Never throws: the change before it worked, so a failure here shows as the page's load error
  async function reload(): Promise<void> {
    setSelected(new Set())
    try {
      const list = await listDives(tripId)
      if (currentTrip.current === tripId) setDives(list)
    } catch (err) {
      if (currentTrip.current === tripId) setError((err as Error).message)
    }
  }

  return { dives, error, selected, toggleOne, toggleAll, saveName, reload }
}
