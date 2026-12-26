import type { ReactElement } from 'react'
import type { ChoiceOption } from '../diveChoices'

// Pick any number of options. Picked ones come back in the options' order
export default function TagButtons({ label, options, values, onChange, disabled = false }: {
  label: string
  options: ChoiceOption[]
  values: string[]
  onChange: (values: string[]) => void
  disabled?: boolean
}): ReactElement {

  // Pressing one adds or removes it
  function toggle(value: string): void {
    const picked = values.includes(value) ? values.filter((other) => other !== value) : [...values, value]
    onChange(options.map((option) => option.value).filter((option) => picked.includes(option)))
  }

  return (
    <fieldset className="choice-buttons" disabled={disabled}>
      <legend>{label}</legend>
      <div className="choice-buttons-row">
        {options.map((option) => (
          <button
            key={option.value}
            type="button"
            className={values.includes(option.value) ? 'choice active' : 'choice'}
            aria-pressed={values.includes(option.value)}
            onClick={() => toggle(option.value)}
          >
            {option.label}
          </button>
        ))}
      </div>
    </fieldset>
  )
}
