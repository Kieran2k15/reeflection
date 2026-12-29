import { describe, expect, test } from 'vitest'
import { CHOICES, choiceLabel, DIVE_TYPES } from './diveChoices'

describe('choiceLabel', () => {

  test("a choice's words", () => {
    expect(choiceLabel('weather', 'partly_cloudy')).toBe('Partly cloudy')
    expect(choiceLabel('suit', '5mm')).toBe('5 mm')
    expect(choiceLabel('cylinder_size_unit', 'cuft')).toBe('cu ft')
  })

  test('null when not set', () => {
    expect(choiceLabel('weather', null)).toBeNull()
  })

  test("the value itself when it isn't one of the choices, ex. one the API added later", () => {
    expect(choiceLabel('weather', 'hail' as 'sunny')).toBe('hail')
  })
})

describe('choice lists', () => {

  test('no choice is listed twice', () => {
    for (const [key, options] of Object.entries(CHOICES)) {
      const values = options.map((option) => option.value)
      expect(new Set(values).size, key).toBe(values.length)
    }
    expect(new Set(DIVE_TYPES.map((type) => type.value)).size).toBe(DIVE_TYPES.length)
  })
})
