import type { ReactElement, ReactNode } from 'react'
import type { LatLng } from '../api'
import { formatCoordinates } from '../coordinates'
import PositionPickerMap from './PositionPickerMap'

// Map, Remove pin, and typed coordinates. Used by ManualDiveForm and DivePositionEditor
export default function PositionPicker({ mapsKey, picked, text, onTextChange, onEnter, computer, near, onRemove, disabled, children }: {
  mapsKey: string
  picked: LatLng | null // the pin to show
  text: string // the coordinates as typed, ex. "8.6533, 97.6452"
  onTextChange: (text: string) => void // typed, or clicked on the map
  onEnter?: () => void // ex. save
  computer: LatLng | null // shown for reference
  near: LatLng | null // where to start, ex. the dive before
  onRemove?: () => void // left out when there's no pin to remove
  disabled: boolean
  children?: ReactNode // ex. a Save button
}): ReactElement {

  // Over the map's corner, so the layout doesn't move. With no map, beside the coordinates
  const removeButton = (overMap: boolean) => onRemove && (
    <button type="button" className={`button button-secondary button-small${overMap ? ' position-picker-remove' : ''}`} onClick={onRemove} disabled={disabled}>
      Remove pin
    </button>
  )

  return (
    <div className="position-picker">

      {mapsKey && (
        <div className="position-picker-frame">
          <PositionPickerMap mapsKey={mapsKey} picked={picked} computer={computer} near={near}
            onPick={(position) => onTextChange(formatCoordinates(position))} />
          {removeButton(true)}
        </div>
      )}

      <div className="position-picker-row">
        <input
          className="text-input"
          value={text}
          onChange={(e) => onTextChange(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === 'Enter' && onEnter) {
              e.preventDefault()
              onEnter()
            }
          }}
          placeholder="8.6533, 97.6452"
          aria-label="Latitude, longitude"
          disabled={disabled}
        />
        {!mapsKey && removeButton(false)}
        {children}
      </div>
    </div>
  )
}
