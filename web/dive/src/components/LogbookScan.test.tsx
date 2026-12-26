// @vitest-environment jsdom
import { render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, test, vi } from 'vitest'
import { getLogbookScan } from '../api'
import LogbookScan from './LogbookScan'

vi.mock('../api', () => ({ getLogbookScan: vi.fn() }))

beforeEach(() => {
  vi.mocked(getLogbookScan).mockReset()
  // jsdom has no object URLs
  URL.createObjectURL = vi.fn(() => 'blob:photo')
  URL.revokeObjectURL = vi.fn()
})

describe('LogbookScan', () => {

  test('shows the page, opening full size on click', async () => {
    vi.mocked(getLogbookScan).mockResolvedValue(new Blob(['jpeg']))
    render(<LogbookScan diveId="d1" />)
    expect(await screen.findByRole('img', { name: 'The logbook page this dive was read from (opens full size)' })).toHaveAttribute('src', 'blob:photo')
    expect(screen.getByRole('link')).toHaveAttribute('href', 'blob:photo')
  })

  test('nothing when the dive has no photo, or it fails to load', async () => {
    vi.mocked(getLogbookScan).mockResolvedValueOnce(null)
    const { container, rerender } = render(<LogbookScan diveId="d1" />)
    await vi.waitFor(() => expect(container).toBeEmptyDOMElement())

    vi.mocked(getLogbookScan).mockRejectedValueOnce(new Error('server down'))
    rerender(<LogbookScan diveId="d2" />)
    await vi.waitFor(() => expect(container).toBeEmptyDOMElement())
  })

  test("frees the photo's memory when leaving the dive", async () => {
    vi.mocked(getLogbookScan).mockResolvedValue(new Blob(['jpeg']))
    const { unmount } = render(<LogbookScan diveId="d1" />)
    await screen.findByRole('img')
    unmount()
    expect(URL.revokeObjectURL).toHaveBeenCalledWith('blob:photo')
  })
})
