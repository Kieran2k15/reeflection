// @vitest-environment jsdom
import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter } from 'react-router'
import { beforeEach, describe, expect, test, vi } from 'vitest'
import { deletePhoto, type Photo } from '../api'
import { uploadPhotos, type PhotoUploadResult } from '../photoUploads'
import DivePhotosTab from './DivePhotosTab'

vi.mock('../api', async (importOriginal) => ({ ...await importOriginal<typeof import('../api')>(), deletePhoto: vi.fn() }))
vi.mock('../photoUploads', () => ({ uploadPhotos: vi.fn() }))

const photo = (id: string): Photo => ({ id, dive_id: 'd1', trip_id: null, taken_at: '2026-12-16T19:01:12', width: 2048, height: 1365 })
const file = (name: string) => new File(['jpeg'], name, { type: 'image/jpeg' })

beforeEach(() => {
  vi.mocked(uploadPhotos).mockReset()
  vi.mocked(deletePhoto).mockReset()
})

function renderTab(photos: Photo[] | null = [], error = '') {
  const onUploaded = vi.fn()
  const onDeleted = vi.fn()
  render(<MemoryRouter><DivePhotosTab diveId="d1" photos={photos} error={error} onUploaded={onUploaded} onDeleted={onDeleted} /></MemoryRouter>)
  return { user: userEvent.setup(), onUploaded, onDeleted }
}

// Picking photos: the drop zone's hidden input
async function pick(user: ReturnType<typeof userEvent.setup>, files: File[]): Promise<void> {
  await user.upload(document.querySelector<HTMLInputElement>('input[type=file]')!, files)
}

describe('DivePhotosTab', () => {

  test('all the photos, and a small tile to add more instead of the big box', async () => {
    vi.mocked(uploadPhotos).mockResolvedValue([])
    const { user } = renderTab([photo('p1'), photo('p2'), photo('p3')])
    expect(screen.getAllByRole('img')).toHaveLength(3)

    expect(screen.getByText('+ Add photos')).toBeInTheDocument()
    expect(screen.queryByText('Drop photos here')).toBeNull()

    // Picking from the tile uploads them too
    await pick(user, [file('more.jpg')])
    expect(uploadPhotos).toHaveBeenCalledWith([expect.objectContaining({ name: 'more.jpg' })], 'd1', expect.any(Function))
  })

  test('uploads the photos picked to this dive, shows progress, then what happened to each, and reads the photos again', async () => {
    let finish: (results: PhotoUploadResult[]) => void = () => {}
    vi.mocked(uploadPhotos).mockImplementation((files, _diveId, onEach) => {
      onEach?.({ file: files[0], uploaded: { id: 'n1', diveId: 'd1', duplicate: false } })
      return new Promise((resolve) => { finish = resolve })
    })
    const { user, onUploaded } = renderTab()
    const files = ['new.jpg', 'again.jpg', 'other.jpg', 'other2.jpg', 'trip.jpg', 'phone.heic'].map(file)
    await pick(user, files)

    expect(uploadPhotos).toHaveBeenCalledWith(files, 'd1', expect.any(Function))
    expect(await screen.findByText('Adding photos... 1 of 6')).toBeInTheDocument()

    finish([
      { file: files[0], uploaded: { id: 'n1', diveId: 'd1', duplicate: false } },
      { file: files[1], uploaded: { id: 'p1', diveId: 'd1', duplicate: true } },
      { file: files[2], uploaded: { id: 'p7', diveId: 'd7', duplicate: true } },
      { file: files[3], uploaded: { id: 'p8', diveId: 'd7', duplicate: true } },
      { file: files[4], uploaded: { id: 'p9', diveId: null, duplicate: true } },
      { file: files[5], error: "HEIC photos can't be read: send it as a JPEG" },
    ])

    const summary = await screen.findByRole('status')
    expect(within(summary).getByText('Added 1 photo.')).toBeInTheDocument()
    expect(within(summary).getByText('1 was already on this dive.')).toBeInTheDocument()
    // Where the ones already uploaded are, without their file names: on another dive (linked), or not on a dive
    expect(summary).toHaveTextContent('2 were already on another dive, so they stay there.')
    expect(within(summary).getByRole('link', { name: 'another dive' })).toHaveAttribute('href', '/dives/d7?tab=photos')
    expect(summary).not.toHaveTextContent('other.jpg')
    expect(within(summary).getByText('1 was already uploaded, not on a dive.')).toBeInTheDocument()
    expect(within(summary).getByText("1 couldn't be added:")).toBeInTheDocument()
    expect(within(summary).getByRole('listitem')).toHaveTextContent("phone.heic: HEIC photos can't be read: send it as a JPEG")
    expect(onUploaded).toHaveBeenCalled()
    expect(screen.getByText('Drop photos here')).toBeInTheDocument()
  })

  test('deletes a photo after asking', async () => {
    vi.mocked(deletePhoto).mockResolvedValue()
    const { user, onDeleted } = renderTab([photo('p1')])

    await user.click(screen.getByRole('button', { name: /^Delete the photo taken at / }))
    expect(screen.getByRole('dialog')).toHaveTextContent('Delete this photo?')
    await user.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Delete' }))

    expect(deletePhoto).toHaveBeenCalledWith('p1')
    expect(onDeleted).toHaveBeenCalledWith('p1')
  })

  test("deleting that fails says why, and keeps the photo", async () => {
    vi.mocked(deletePhoto).mockRejectedValue(new Error('server down'))
    const { user, onDeleted } = renderTab([photo('p1')])

    await user.click(screen.getByRole('button', { name: /^Delete the photo/ }))
    await user.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Delete' }))

    expect(await within(screen.getByRole('dialog')).findByText('server down')).toBeInTheDocument()
    expect(onDeleted).not.toHaveBeenCalled()
  })

  test('loading (no box to drop in yet), then none yet: the big box', () => {
    const { unmount } = render(<MemoryRouter><DivePhotosTab diveId="d1" photos={null} error="" onUploaded={() => {}} onDeleted={() => {}} /></MemoryRouter>)
    expect(screen.getByText('Loading photos...')).toBeInTheDocument()
    expect(document.querySelector('input[type=file]')).toBeNull()
    unmount()

    renderTab([])
    expect(screen.getByText('Drop photos here')).toBeInTheDocument()
    expect(screen.queryByText('+ Add photos')).toBeNull()
  })

  test('a failure to load says why', () => {
    renderTab(null, 'server down')
    expect(screen.getByText("Couldn't load the photos: server down")).toBeInTheDocument()
    expect(screen.queryByText('Loading photos...')).toBeNull()
  })
})
