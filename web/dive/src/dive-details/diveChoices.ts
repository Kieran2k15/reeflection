import type { DiveDetails, DiveType } from '../api'

// Choice details, with their labels, in display order

export type ChoiceKey = 'entry' | 'weather' | 'body_of_water' | 'visibility' | 'waves' | 'current' | 'surge' | 'suit'
  | 'weighting' | 'cylinder_material' | 'cylinder_size_unit' | 'gas'

export type ChoiceOption = { value: string, label: string }

const STRENGTH: ChoiceOption[] = [
  { value: 'none', label: 'None' }, { value: 'light', label: 'Light' }, { value: 'medium', label: 'Medium' }, { value: 'strong', label: 'Strong' },
]

export const CHOICES: Record<ChoiceKey, ChoiceOption[]> = {
  entry: [{ value: 'boat', label: 'Boat' }, { value: 'shore', label: 'Shore' }, { value: 'other', label: 'Other' }],
  weather: [
    { value: 'sunny', label: 'Sunny' }, { value: 'partly_cloudy', label: 'Partly cloudy' }, { value: 'cloudy', label: 'Cloudy' },
    { value: 'rainy', label: 'Rainy' }, { value: 'windy', label: 'Windy' }, { value: 'foggy', label: 'Foggy' },
  ],
  body_of_water: [
    { value: 'ocean', label: 'Ocean' }, { value: 'lake', label: 'Lake' }, { value: 'quarry', label: 'Quarry' },
    { value: 'river', label: 'River' }, { value: 'other', label: 'Other' },
  ],
  visibility: [{ value: 'high', label: 'High' }, { value: 'average', label: 'Average' }, { value: 'low', label: 'Low' }],
  waves: [{ value: 'none', label: 'None' }, { value: 'small', label: 'Small' }, { value: 'medium', label: 'Medium' }, { value: 'large', label: 'Large' }],
  current: STRENGTH,
  surge: STRENGTH,
  // From least to most protection
  suit: [
    { value: 'none', label: 'None' }, { value: 'rash_guard', label: 'Rash guard' }, { value: 'shorty', label: 'Shorty' },
    { value: '3mm', label: '3 mm' }, { value: '5mm', label: '5 mm' }, { value: '7mm', label: '7 mm' },
    { value: 'semi_dry', label: 'Semi-dry' }, { value: 'dry_suit', label: 'Dry suit' },
  ],
  weighting: [{ value: 'too_light', label: 'Too light' }, { value: 'good', label: 'Good' }, { value: 'too_heavy', label: 'Too heavy' }],
  cylinder_material: [{ value: 'steel', label: 'Steel' }, { value: 'aluminium', label: 'Aluminium' }, { value: 'other', label: 'Other' }],
  cylinder_size_unit: [{ value: 'l', label: 'L' }, { value: 'cuft', label: 'cu ft' }],
  gas: [{ value: 'air', label: 'Air' }, { value: 'nitrox', label: 'Nitrox' }, { value: 'trimix', label: 'Trimix' }, { value: 'rebreather', label: 'Rebreather' }],
}

// The words for a choice's value, ex. "Partly cloudy". null when it isn't set
export function choiceLabel(key: ChoiceKey, value: DiveDetails[ChoiceKey]): string | null {
  if (value === null) return null
  return CHOICES[key].find((option) => option.value === value)?.label ?? value
}

// The kinds of dive, any number of them: the site, then the style
export const DIVE_TYPES: { value: DiveType, label: string }[] = [
  { value: 'reef', label: 'Reef' },
  { value: 'wall', label: 'Wall' },
  { value: 'wreck', label: 'Wreck' },
  { value: 'cave', label: 'Cave' },
  { value: 'cavern', label: 'Cavern' },
  { value: 'mine', label: 'Mine' },
  { value: 'ice', label: 'Ice' },
  { value: 'kelp', label: 'Kelp' },
  { value: 'muck', label: 'Muck' },
  { value: 'blue_water', label: 'Blue water' },
  { value: 'altitude', label: 'Altitude' },
  { value: 'pool', label: 'Pool' },
  { value: 'drift', label: 'Drift' },
  { value: 'night', label: 'Night' },
  { value: 'deep', label: 'Deep' },
  { value: 'deco', label: 'Deco' },
  { value: 'technical', label: 'Technical' },
  { value: 'sidemount', label: 'Sidemount' },
  { value: 'training', label: 'Training' },
  { value: 'photo', label: 'Photo' },
  { value: 'scientific', label: 'Scientific' },
  { value: 'search_recovery', label: 'Search & recovery' },
  { value: 'spearfishing', label: 'Spearfishing' },
]
