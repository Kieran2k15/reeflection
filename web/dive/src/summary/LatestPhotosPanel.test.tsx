// @vitest-environment jsdom
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter } from 'react-router'
import { beforeEach, describe, expect, test, vi } from 'vitest'
import { getPhotos, type Photo } from '../api'
import LatestPhotosPanel from './LatestPhotosPanel'

vi.mock('../api', async (importOriginal) => ({ ...await importOriginal<typeof import('../api')>(), getPhotos: vi.fn() }))

// Newest first, as the API sends them
const photo = (n: number): Photo =>
  ({ id: `p${n}`, dive_id: null, trip_id: null, taken_at: `2026-12-${String(30 - n).padStart(2, '0')}T10:00:00`, width: 2048, height: 1365 })

beforeEach(() => {
  vi.mocked(getPhotos).mockReset()
})

function renderPanel(readOnly = false) {
  render(<MemoryRouter><LatestPhotosPanel readOnly={readOnly} /></MemoryRouter>)
  return userEvent.setup()
}

describe('LatestPhotosPanel', () => {

  test('the newest eight, and a link to all of them', async () => {
    vi.mocked(getPhotos).mockResolvedValue(Array.from({ length: 12 }, (_, i) => photo(i + 1)))
    renderPanel()

    expect(await screen.findByRole('heading', { name: 'Latest photos' })).toBeInTheDocument()
    const tiles = screen.getAllByRole('img')
    expect(tiles).toHaveLength(8)
    expect(tiles[0]).toHaveAttribute('src', expect.stringContaining('/p1/thumb'))
    expect(screen.getByRole('link', { name: 'All 12' })).toHaveAttribute('href', '/photos')
  })

  test('while they load, empty tiles hold their place', () => {
    vi.mocked(getPhotos).mockReturnValue(new Promise(() => {}))
    renderPanel()
    expect(screen.getByRole('heading', { name: 'Latest photos' })).toBeInTheDocument()
    expect(document.querySelectorAll('.photo-tile')).toHaveLength(8)
    expect(screen.queryByRole('img')).toBeNull()
    expect(screen.queryByRole('link', { name: /^All/ })).toBeNull()
  })

  test('a click opens the viewer', async () => {
    vi.mocked(getPhotos).mockResolvedValue([photo(1), photo(2)])
    const user = renderPanel()
    await user.click((await screen.findAllByRole('img'))[1])
    expect(screen.getByRole('dialog')).toBeInTheDocument()
  })

  test("no photos, or they don't load: nothing", async () => {
    vi.mocked(getPhotos).mockResolvedValue([])
    const { unmount } = render(<MemoryRouter><LatestPhotosPanel readOnly={false} /></MemoryRouter>)
    await vi.waitFor(() => expect(screen.queryByRole('heading', { name: 'Latest photos' })).toBeNull())
    unmount()

    vi.mocked(getPhotos).mockRejectedValue(new Error('Server error'))
    renderPanel()
    await vi.waitFor(() => expect(screen.queryByRole('heading', { name: 'Latest photos' })).toBeNull())
  })
})
