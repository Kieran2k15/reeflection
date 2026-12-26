import type { ReactElement } from 'react'
import ChoiceButtons from './ChoiceButtons'

const WATER_TYPES = [{ value: 'salt', label: 'Salt' }, { value: 'fresh', label: 'Fresh' }]

// Salt or fresh, for manual and scanned dives
export default function WaterTypeButtons({ value, onChange, disabled }: {
  value: 'salt' | 'fresh'
  onChange: (value: 'salt' | 'fresh') => void
  disabled: boolean
}): ReactElement {
  // Always one picked, so pressing the picked one keeps it
  return (
    <ChoiceButtons label="Water type" options={WATER_TYPES} value={value} disabled={disabled}
      onChange={(picked) => { if (picked) onChange(picked === 'fresh' ? 'fresh' : 'salt') }} />
  )
}
