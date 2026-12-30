// @vitest-environment jsdom
import { fireEvent, render } from '@testing-library/react'
import { describe, expect, test } from 'vitest'
import TripCover from './TripCover'

const MANTA = 'da26e91d-7be0-f7bb-b7c1-f06f8f5acd24' // a sketch
const PHOTO = '00000000-0000-4000-8000-0000000000b1'

describe('TripCover', () => {

  test('a sketch: its water and scene', () => {
    const { container } = render(<TripCover id="t1" cover={MANTA} />)
    expect(container.querySelectorAll('svg image')).toHaveLength(2)
    expect(container.querySelector('img')).toBeNull()
  })

  test("one of the user's photos: its thumbnail", () => {
    const { container } = render(<TripCover id="t1" cover={PHOTO} />)
    expect(container.querySelector('img')?.getAttribute('src')).toBe(`/dive/pictures/${PHOTO}/thumb`)
    expect(container.querySelector('img')).toHaveAttribute('loading', 'lazy') // the picker lists them all
  })

  // ex. a photo deleted since, or a sketch that was removed
  test("a photo that won't load: the trip's default sketch instead", () => {
    const { container } = render(<TripCover id="t1" cover={PHOTO} />)
    fireEvent.error(container.querySelector('img')!)
    expect(container.querySelector('img')).toBeNull()
    expect(container.querySelectorAll('svg image')).toHaveLength(2)
  })

  test('none picked: the default sketch', () => {
    const { container } = render(<TripCover id="t1" cover={null} />)
    expect(container.querySelector('svg')).not.toBeNull()
  })
})
