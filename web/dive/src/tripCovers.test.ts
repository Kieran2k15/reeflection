import { describe, expect, test } from 'vitest'
import { coverUrls, hasDrawing } from './tripCovers'

// The manta's and crab's picture IDs, their drawings' file names
const MANTA = 'da26e91d-7be0-f7bb-b7c1-f06f8f5acd24'
const CRAB = '5a39065d-3c53-235b-3e3e-207486b638ae'

describe('trip covers', () => {

  test('knows which pictures have a drawing', () => {
    expect(hasDrawing(MANTA)).toBe(true)
    expect(hasDrawing('00000000-0000-4000-8000-000000000001')).toBe(false)
    expect(hasDrawing(null)).toBe(false)
  })

  // Small drawings are inlined as data URLs, so compare scenes with each other rather than with file names
  test('a picked scene is used, on the same water as the default', () => {
    const picked = coverUrls('t-sipadan', MANTA)
    expect(picked.scene).toBe(coverUrls('t-cozumel', MANTA).scene)
    expect(picked.scene).not.toBe(coverUrls('t-sipadan', CRAB).scene)
    expect(picked.water).toBe(coverUrls('t-sipadan', null).water)
  })

  test('the default is the same every time for a trip', () => {
    expect(coverUrls('t-sipadan', null)).toEqual(coverUrls('t-sipadan', null))
  })

  test('a picture without a drawing gets the default', () => {
    expect(coverUrls('t-sipadan', '00000000-0000-4000-8000-000000000001')).toEqual(coverUrls('t-sipadan', null))
  })
})
