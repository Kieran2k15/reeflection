import type { ReactElement } from 'react'
import type { ChoiceOption } from '../diveChoices'

// Pick one, like a radio group. Pressing the picked one clears it
export default function ChoiceButtons({ label, options, value, onChange, disabled = false }: {
  label: string
  options: ChoiceOption[]
  value: string // '' for none picked
  onChange: (value: string) => void
  disabled?: boolean
}): ReactElement {
  return (
    <fieldset className="choice-buttons" disabled={disabled}>
      <legend>{label}</legend>
      <div className="choice-buttons-row">
        {options.map((option) => (
          <button
            key={option.value}
            type="button"
            className={option.value === value ? 'choice active' : 'choice'}
            aria-pressed={option.value === value}
            onClick={() => onChange(option.value === value ? '' : option.value)}
          >
            {option.label}
          </button>
        ))}
      </div>
    </fieldset>
  )
}
