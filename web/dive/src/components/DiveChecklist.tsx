import { useRef, useState, type ReactElement } from 'react'
import { type Dive } from '../api'
import { formatDate } from '../format'

// A list of dives to tick, for the New trip and Add dives dialogs: how many are picked, and a checkbox per dive.
// Shift-click ticks or unticks a range. Dives already in a trip are hidden unless asked for,
// since dives are usually added from ones not in a trip yet
export default function DiveChecklist({ dives, chosen, setChosen, disabled }: {
  dives: Dive[] // newest first
  chosen: Set<string> // IDs of the ticked dives
  setChosen: (update: (current: Set<string>) => Set<string>) => void
  disabled: boolean
}): ReactElement {

  // Leave out the dives that are in a trip already
  const [hideInTrip, setHideInTrip] = useState(true)

  // The last dive clicked, where a shift-click range starts
  const anchor = useRef<string | null>(null)

  // Whether shift was held on the last mouse press in the list.
  // Read from mousedown, since clicking a label sends the checkbox a second click without shift
  const shiftHeld = useRef(false)

  // The dives listed: ones not in a trip, plus any already picked, or all of them
  const shown = dives.filter((dive) => !hideInTrip || dive.trip_id === null || chosen.has(dive.id))

  // Checkbox per dive. Shift-click sets every dive between the last one clicked and this one, like this one
  function toggle(id: string): void {

    const ids = shown.map((dive) => dive.id)
    const from = anchor.current === null ? -1 : ids.indexOf(anchor.current)
    const to = ids.indexOf(id)
    const range = shiftHeld.current && from !== -1 ? ids.slice(Math.min(from, to), Math.max(from, to) + 1) : [id]

    anchor.current = id
    shiftHeld.current = false

    setChosen((current) => {
      const picking = !current.has(id)
      const next = new Set(current)
      for (const rangeId of range) {
        if (picking) next.add(rangeId)
        else next.delete(rangeId)
      }
      return next
    })
  }

  return (
    <>
      {/* How many are picked, and whether to list dives already in a trip */}
      <div className="dive-checklist-head">
        <span>{chosen.size} {chosen.size === 1 ? 'dive' : 'dives'} selected</span>
        <label className="muted">
          <input type="checkbox" checked={hideInTrip} onChange={(e) => setHideInTrip(e.target.checked)} />
          {' '}Hide dives already in a trip
        </label>
      </div>

      {/* How to pick a range, whenever there's more than one dive to pick */}
      {shown.length > 1 && (
        <p className="dive-checklist-tip">
          Tip: hold <kbd>Shift</kbd> to pick a range
        </p>
      )}

      {/* The dives to pick from, newest first */}
      {shown.length === 0 && <p className="muted">{hideInTrip ? 'No dives to add. Every dive is in a trip already.' : 'No dives to add.'}</p>}
      {shown.length > 0 && (
        <ul
          className="dive-checklist"
          onMouseDown={(e) => {
            shiftHeld.current = e.shiftKey

            // Stops shift-click selecting the text in between
            if (e.shiftKey) e.preventDefault()
          }}
        >
          {shown.map((dive) => (
            <li key={dive.id}>
              <label>
                <input type="checkbox" checked={chosen.has(dive.id)} onChange={() => toggle(dive.id)} disabled={disabled} />
                <span className="dive-checklist-date">{formatDate(dive.start_time_local)}</span>
                <span className="dive-checklist-place">
                  {dive.location ?? 'Unknown location'}
                  {dive.site_name && <span className="muted"> · {dive.site_name}</span>}
                </span>
                {dive.trip_id && <span className="muted">In a trip</span>}
              </label>
            </li>
          ))}
        </ul>
      )}
    </>
  )
}
