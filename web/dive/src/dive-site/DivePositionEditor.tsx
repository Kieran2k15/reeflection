import { useState, type ReactElement } from 'react'
import { getDive, setDivePosition, type Dive, type LatLng } from '../api'
import { formatCoordinates, parseCoordinates } from './coordinates'
import { formatDiveWhen } from '../shared/format'
import { divePosition, positionSetByDiver } from './DiveSiteMap'
import PositionPicker from './PositionPicker'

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
    } catch {
      setError('Saved. Reload the page to see the changes')
    } finally {
      setSaving(false)
    }
  }

  // Save button: the typed coordinates, or why they can't be saved
  function saveTyped(): void {
    if (!typed) {
      setError('Enter coordinates like 8.6533, 97.6452')
      return
    }
    save(typed)
  }

  const nearbyPosition = nearby ? divePosition(nearby) : null

  return (
    <div className="position-editor">

      {/* Where the position shown comes from, when it isn't the diver's own */}
      {!setByDiver && (
        <p className="muted">
          {computer
            ? `From the dive computer's GPS: ${formatCoordinates(computer)}`
            : 'No position yet. Click the map to add one.'}
        </p>
      )}

      {/* Remove pin goes back to the computer's position, or none */}
      <PositionPicker
        key={`${dive.id} ${current ? formatCoordinates(current) : ''}`}
        mapsKey={mapsKey}
        picked={setByDiver || !unchanged ? typed : null}
        text={text}
        onTextChange={(changed) => {
          setText(changed)
          setError('')
        }}
        onEnter={saveTyped}
        computer={computer}
        near={nearbyPosition}
        onRemove={setByDiver ? () => save(null) : undefined}
        disabled={saving}
      >
        <button className="button button-small" onClick={saveTyped} disabled={saving || unchanged || text.trim() === ''}>
          {saving ? 'Saving...' : 'Save position'}
        </button>
      </PositionPicker>

      <div className="position-editor-row">
        {/* The spot of a dive close in time, ex. the same boat a dive earlier. Not when the dive is there already */}
        {nearby && nearbyPosition && (current === null || formatCoordinates(nearbyPosition) !== formatCoordinates(current)) && (
          <button className="button button-secondary button-small" onClick={() => save(nearbyPosition)} disabled={saving}>
            Same spot as {formatDiveWhen(nearby)}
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
