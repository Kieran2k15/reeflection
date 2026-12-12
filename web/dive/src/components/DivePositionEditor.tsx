import { useState, type ReactElement } from 'react'
import { getDive, setDivePosition, type Dive, type LatLng } from '../api'
import { formatCoordinates, parseCoordinates } from '../coordinates'
import { formatDate, formatTime } from '../format'
import { divePosition, positionSetByDiver } from './DiveSiteMap'
import PositionPickerMap from './PositionPickerMap'

// Where the dive was: from the dive computer's GPS, or set here by clicking the map, typing coordinates,
// or using a nearby dive's spot. The computer's position is kept, so removing yours goes back to it
export default function DivePositionEditor({ dive, mapsKey, nearby, onChange }: {
  dive: Dive
  mapsKey: string
  nearby: Dive | null // a dive close in time with a position, ex. the one before on the same boat
  onChange: (dive: Dive) => void // the dive, read again once a change is saved
}): ReactElement {

  // The dive computer's own position: where the dive started, or ended
  const computer = filePosition(dive)
  const setByDiver = positionSetByDiver(dive)

  // The coordinates being edited, as text. Starts on the dive's position, if it has one
  const current = divePosition(dive)
  const [text, setText] = useState(current ? formatCoordinates(current) : '')

  const [saving, setSaving] = useState(false)
  const [error, setError] = useState('')

  const typed = parseCoordinates(text)
  // Nothing to save when the text is the position the dive already has
  const unchanged = typed !== null && current !== null && formatCoordinates(typed) === formatCoordinates(current)

  // Saves a position (or clears it with null), then reads the dive again so the page shows the new position and location
  async function save(position: LatLng | null): Promise<void> {

    setSaving(true)
    setError('')

    try {
      await setDivePosition(dive.id, position)
    } catch (err) {
      setError(`Couldn't save the position: ${(err as Error).message}`)
      setSaving(false)
      return
    }

    // Saved by now, so a failure here is only about showing it
    try {
      const updated = await getDive(dive.id)
      if (updated) {
        onChange(updated)
        const shown = divePosition(updated)
        setText(shown ? formatCoordinates(shown) : '')
      }
    } catch (err) {
      setError(`Saved, but couldn't load the dive again: ${(err as Error).message}. Reload the page to see it`)
    } finally {
      setSaving(false)
    }
  }

  // Save button: the typed coordinates, or why they can't be saved
  function saveTyped(): void {
    if (!typed) {
      setError('Enter a latitude and longitude, ex. 8.6533, 97.6452')
      return
    }
    save(typed)
  }

  const nearbyPosition = nearby ? divePosition(nearby) : null

  return (
    <div className="position-editor">

      {/* Where the position shown comes from */}
      <p className="muted">
        {setByDiver && 'Set by you. '}
        {setByDiver && computer && "The dive computer's GPS is kept, and used again if you remove yours."}
        {!setByDiver && computer && `From the dive computer's GPS: ${formatCoordinates(computer)}`}
        {!setByDiver && !computer && "The dive computer didn't record a position. Click the map, or enter coordinates."}
      </p>

      {/* Click to place the dive. The computer's position stays on the map for reference */}
      {/* Starts again on each saved position, ex. after "Same spot as" or removing yours */}
      {mapsKey && (
        <PositionPickerMap
          key={`${dive.id} ${current ? formatCoordinates(current) : ''}`}
          mapsKey={mapsKey}
          picked={setByDiver || !unchanged ? typed : null}
          computer={computer}
          near={nearbyPosition}
          onPick={(position) => {
            setText(formatCoordinates(position))
            setError('')
          }}
        />
      )}

      {/* The coordinates, typed or pasted (ex. from Google Maps), or filled in by clicking the map */}
      <div className="position-editor-row">
        <input
          className="text-input"
          value={text}
          onChange={(e) => {
            setText(e.target.value)
            setError('')
          }}
          onKeyDown={(e) => {
            if (e.key === 'Enter') {
              e.preventDefault()
              saveTyped()
            }
          }}
          placeholder="ex. 8.6533, 97.6452"
          aria-label="Latitude, longitude"
          disabled={saving}
        />
        <button className="button button-small" onClick={saveTyped} disabled={saving || unchanged || text.trim() === ''}>
          {saving ? 'Saving...' : 'Save position'}
        </button>
      </div>

      <div className="position-editor-row">
        {/* The spot of a dive close in time, ex. the same boat a dive earlier. Not when the dive is there already */}
        {nearby && nearbyPosition && (current === null || formatCoordinates(nearbyPosition) !== formatCoordinates(current)) && (
          <button className="button button-secondary button-small" onClick={() => save(nearbyPosition)} disabled={saving}>
            Same spot as {formatDate(nearby.start_time_local)} · {formatTime(nearby.start_time_local)}
          </button>
        )}

        {/* Forget the diver's position: back to the computer's, or none */}
        {setByDiver && (
          <button className="button button-secondary button-small" onClick={() => save(null)} disabled={saving}>
            {computer ? "Use the dive computer's position" : 'Remove position'}
          </button>
        )}
      </div>

      {error && <p className="error">{error}</p>}
    </div>
  )
}

// The position in the dive's file: the start, or the end if the start has none. null if neither
function filePosition(dive: Dive): LatLng | null {
  return divePosition({ ...dive, position: null })
}
