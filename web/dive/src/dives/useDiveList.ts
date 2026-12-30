import { useEffect, useRef, useState } from 'react'
import { getDive, listDives, updateDive, type Dive, type DiveChanges } from '../api'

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

  // Counts the loads (a trip's first load, or a reload), so only the newest one's answer is shown
  const latestLoad = useRef(0)

  // The trip the list is for now, so an action from the trip before can't reload this one
  const currentTrip = useRef(tripId)

  // Counts the name saves for each dive, so only the newest one's read-back is shown
  const nameSaves = useRef(new Map<string, number>())

  // Load the dives again when going to a different trip
  useEffect(() => {

    currentTrip.current = tripId
    const load = ++latestLoad.current

    setDives(null)
    setError('')
    setSelected(new Set())

    listDives(tripId)
      .then((list) => { if (load === latestLoad.current) setDives(list) })
      .catch((err) => { if (load === latestLoad.current) setError(err.message) })

    // Going to another trip, or leaving the page: this load's answer no longer counts
    return () => { latestLoad.current++ }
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
    const save = (nameSaves.current.get(dive.id) ?? 0) + 1
    nameSaves.current.set(dive.id, save)

    await updateDive(dive.id, changes)
    const trimmed = (value: string | undefined, before: string | null) => (value === undefined ? before : value.trim() || null)
    setDives((list) => list?.map((d) => d.id !== dive.id ? d : {
      ...d,
      site_name: trimmed(changes.site_name, d.site_name),
      location: trimmed(changes.location, d.location),
    }) ?? null)

    // Then read it back: a cleared location falls back to the position's or the file's, which only the API knows.
    // Only for the newest save of this dive, so a slow read-back can't undo a later change.
    // If it fails, the guess above stays until the list is reloaded
    getDive(dive.id)
      .then((updated) => {
        if (!updated || nameSaves.current.get(dive.id) !== save) return
        setDives((list) => list?.map((d) => d.id !== dive.id ? d : { ...d, site_name: updated.site_name, location: updated.location }) ?? null)
      })
      .catch(() => {})
  }

  // Loads the list again, ex. after the checked dives were deleted or moved to another trip.
  // Never throws: the change before it worked, so a failure here shows as the page's load error
  async function reload(): Promise<void> {

    // From the trip before (ex. a slow move finishing after going to another trip): leave this one alone
    if (currentTrip.current !== tripId) return

    const load = ++latestLoad.current
    setSelected(new Set())

    try {
      const list = await listDives(tripId)
      if (load === latestLoad.current) setDives(list)
    } catch (err) {
      if (load === latestLoad.current) setError((err as Error).message)
    }
  }

  return { dives, error, selected, toggleOne, toggleAll, saveName, reload }
}
