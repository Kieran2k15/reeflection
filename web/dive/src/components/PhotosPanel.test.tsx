// @vitest-environment jsdom
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, test, vi } from 'vitest'
import type { Photo } from '../api'
import PhotosPanel, { OVERVIEW_PHOTOS } from './PhotosPanel'

const photo = (n: number): Photo => ({ id: `p${n}`, dive_id: 'd1', trip_id: null, taken_at: `2026-12-16T19:0${n}:00`, width: 2048, height: 1365 })
const photos = (count: number) => Array.from({ length: count }, (_, i) => photo(i + 1))

describe('PhotosPanel', () => {

  test(`the first ${OVERVIEW_PHOTOS} photos, each opening full size, and a link to all of them`, async () => {
    const onShowAll = vi.fn()
    render(<PhotosPanel addLabel="Add photos from this dive" photos={photos(9)} readOnly={false} onShowAll={onShowAll} />)

    const images = screen.getAllByRole('img')
    expect(images).toHaveLength(OVERVIEW_PHOTOS)
    expect(images[0]).toHaveAttribute('src', '/dive/pictures/p1/thumb')
    expect(images[0].closest('a')).toHaveAttribute('href', '/dive/pictures/p1/full')
    expect(images[0]).toHaveAccessibleName(/^Photo taken at .*1.* \(opens full size\)$/)

    await userEvent.click(screen.getByRole('button', { name: 'All 9 photos →' }))
    expect(onShowAll).toHaveBeenCalled()
  })

  test('none yet: just a slim prompt to add some, opening the Photos tab, and nothing for a read-only session', async () => {
    const onShowAll = vi.fn()
    const { container, rerender } = render(<PhotosPanel addLabel="Add photos from this dive" photos={[]} readOnly={false} onShowAll={onShowAll} />)
    expect(screen.queryByRole('heading')).toBeNull()
    await userEvent.click(screen.getByRole('button', { name: 'Add photos from this dive' }))
    expect(onShowAll).toHaveBeenCalled()

    rerender(<PhotosPanel addLabel="Add photos from this dive" photos={[]} readOnly onShowAll={onShowAll} />)
    expect(container).toBeEmptyDOMElement()
  })

  test("read-only: the photos, but no link to the Photos tab (it's not shown to them)", () => {
    render(<PhotosPanel addLabel="Add photos from this dive" photos={photos(2)} readOnly onShowAll={() => {}} />)
    expect(screen.getAllByRole('img')).toHaveLength(2)
    expect(screen.queryByRole('button')).toBeNull()
  })

  test("a trip's: its own prompt, and the day on each photo", () => {
    const { rerender } = render(<PhotosPanel addLabel="Add photos from this trip" photos={[]} readOnly={false} onShowAll={() => {}} />)
    expect(screen.getByRole('button', { name: 'Add photos from this trip' })).toBeInTheDocument()

    rerender(<PhotosPanel addLabel="Add photos from this trip" withDay photos={photos(1)} readOnly={false} onShowAll={() => {}} />)
    expect(screen.getByRole('img')).toHaveAccessibleName(/^Photo taken at Dec 16, .*\(opens full size\)$/)
  })

  // A trip's panel has a heading, with the link to all of them beside it
  test('with a heading, the link to all of them is beside it', () => {
    render(<PhotosPanel heading="Photos" addLabel="Add photos from this trip" photos={photos(5)} readOnly={false} onShowAll={() => {}} />)
    const heading = screen.getByRole('heading', { name: 'Photos' })
    expect(heading.parentElement).toContainElement(screen.getByRole('button', { name: 'All 5 photos →' }))
  })

  test('nothing while they load', () => {
    const { container } = render(<PhotosPanel addLabel="Add photos from this dive" photos={null} readOnly={false} onShowAll={() => {}} />)
    expect(container).toBeEmptyDOMElement()
  })
})
