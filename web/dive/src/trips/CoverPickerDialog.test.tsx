// @vitest-environment jsdom
import { fireEvent, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, test, vi } from 'vitest'
import { getDrawings, getPhotos, setTripCover, type Photo, type Picture, type Trip } from '../api'
import { makeTrip } from '../test/fixtures'
import { defaultPicture } from './tripCovers'
import CoverPickerDialog from './CoverPickerDialog'

vi.mock('../api', async (importOriginal) => ({
  ...await importOriginal<typeof import('../api')>(),
  getDrawings: vi.fn(),
  getPhotos: vi.fn(),
  setTripCover: vi.fn(),
}))

// Two built-in drawings (the manta and the crab), one whose drawing is gone from the web app, and a photo (no drawing yet)
const MANTA: Picture = { id: 'da26e91d-7be0-f7bb-b7c1-f06f8f5acd24' }
const CRAB: Picture = { id: '5a39065d-3c53-235b-3e3e-207486b638ae' }
const GONE: Picture = { id: '00000000-0000-4000-8000-000000000001' }
const PHOTO: Picture = { id: '00000000-0000-4000-8000-000000000002' }

// Two of the trip's photos
const photo = (id: string): Photo => ({ id, dive_id: 'd1', trip_id: null, taken_at: '2026-05-09T10:20:00', width: 2048, height: 1365 })
const BOAT = photo('00000000-0000-4000-8000-0000000000b1')
const TURTLE = photo('00000000-0000-4000-8000-0000000000b2')

beforeEach(() => {
  vi.mocked(getDrawings).mockReset().mockResolvedValue([MANTA, CRAB, GONE, PHOTO])
  vi.mocked(getPhotos).mockReset().mockResolvedValue([])
  vi.mocked(setTripCover).mockReset().mockResolvedValue(undefined)
})

// Opens the picker for a trip and waits for the pictures
async function renderPicker(trip: Trip) {
  const onClose = vi.fn()
  const onPicked = vi.fn()
  render(<CoverPickerDialog trip={trip} onClose={onClose} onPicked={onPicked} />)
  await screen.findByRole('button', { name: /^(Sketch|Photo) 1$/ })
  return { onClose, onPicked, user: userEvent.setup() }
}

// The label of the picture that shows as picked on the tab showing, ex. 'Sketch 1'. null when it's on the other tab
function picked(): string | null {
  return document.querySelector('.cover-option[aria-pressed="true"]')?.getAttribute('aria-label') ?? null
}

describe('CoverPickerDialog', () => {

  test('offers the default and the sketches it can draw, with the current one picked', async () => {
    await renderPicker(makeTrip({ id: 't1', name: 'Sipadan', cover_id: MANTA.id }))
    const options = [...document.querySelectorAll('.cover-option')].map((option) => option.getAttribute('aria-label'))
    expect(options).toEqual(['Default', 'Sketch 1', 'Sketch 2'])
    expect(picked()).toBe('Sketch 1')
  })

  test('a trip with no picture picked shows the default as picked', async () => {
    await renderPicker(makeTrip({ id: 't1', name: 'Sipadan' }))
    expect(picked()).toBe('Default')
  })

  test("the trip's default drawing is only offered once, as the default", async () => {
    const usual = defaultPicture('t1')
    expect([MANTA.id, CRAB.id]).not.toContain(usual)
    vi.mocked(getDrawings).mockResolvedValue([MANTA, { id: usual }, CRAB])

    await renderPicker(makeTrip({ id: 't1', name: 'Sipadan', cover_id: usual }))
    const options = [...document.querySelectorAll('.cover-option')].map((option) => option.getAttribute('aria-label'))
    expect(options).toEqual(['Default', 'Sketch 1', 'Sketch 2'])
    expect(picked()).toBe('Default')
  })

  // Clicking another picture moves the highlight, but "Current" stays on the saved one until it's saved
  test('marks the saved picture as current', async () => {
    const { user } = await renderPicker(makeTrip({ id: 't1', name: 'Sipadan', cover_id: CRAB.id }))
    const current = (): string[] => [...document.querySelectorAll('.cover-option')]
      .filter((option) => option.textContent?.includes('Current'))
      .map((option) => option.getAttribute('aria-label') ?? '')
    expect(current()).toEqual(['Sketch 2'])

    await user.click(screen.getByRole('button', { name: 'Sketch 1' }))
    expect(current()).toEqual(['Sketch 2'])
  })

  test('a trip on its default marks the default as current', async () => {
    await renderPicker(makeTrip({ id: 't1', name: 'Sipadan' }))
    expect(screen.getByRole('button', { name: 'Default' })).toHaveTextContent('DefaultCurrent')
  })

  test('a picture that is not offered shows as the default', async () => {
    await renderPicker(makeTrip({ id: 't1', name: 'Sipadan', cover_id: GONE.id }))
    expect(picked()).toBe('Default')
  })

  test('says it is loading, and Save waits for the pictures', () => {
    vi.mocked(getDrawings).mockReturnValue(new Promise(() => {}))
    render(<CoverPickerDialog trip={makeTrip({ id: 't1', name: 'Sipadan' })} onClose={vi.fn()} onPicked={vi.fn()} />)
    expect(screen.getByText('Loading pictures...')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Save' })).toBeDisabled()
    expect(screen.getByRole('button', { name: 'Cancel' })).toBeEnabled()
  })

  // Save stays off so it can't reset the trip to the default, but the dialog can still be closed
  test('says when the pictures could not be loaded, and can still be closed', async () => {
    vi.mocked(getDrawings).mockRejectedValue(new Error('server down'))
    const onClose = vi.fn()
    render(<CoverPickerDialog trip={makeTrip({ id: 't1', name: 'Sipadan' })} onClose={onClose} onPicked={vi.fn()} />)
    expect(await screen.findByText("Couldn't load the pictures: server down")).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Save' })).toBeDisabled()

    await userEvent.setup().click(screen.getByRole('button', { name: 'Cancel' }))
    expect(onClose).toHaveBeenCalled()
  })

  test('saves the picked picture by its ID', async () => {
    const { onPicked, user } = await renderPicker(makeTrip({ id: 't1', name: 'Sipadan' }))
    await user.click(screen.getByRole('button', { name: 'Sketch 1' }))
    expect(picked()).toBe('Sketch 1')
    expect(setTripCover).not.toHaveBeenCalled()

    await user.click(screen.getByRole('button', { name: 'Save' }))
    expect(setTripCover).toHaveBeenCalledWith('t1', MANTA.id)
    expect(onPicked).toHaveBeenCalledWith('t1', MANTA)
  })

  test('double-clicking a picture saves it straight away, once', async () => {
    const { onPicked, user } = await renderPicker(makeTrip({ id: 't1', name: 'Sipadan' }))
    await user.dblClick(screen.getByRole('button', { name: 'Sketch 2' }))
    expect(setTripCover).toHaveBeenCalledTimes(1)
    expect(setTripCover).toHaveBeenCalledWith('t1', CRAB.id)
    expect(onPicked).toHaveBeenCalledWith('t1', CRAB)
  })

  test('going back to the default saves null', async () => {
    const { onPicked, user } = await renderPicker(makeTrip({ id: 't1', name: 'Sipadan', cover_id: MANTA.id }))
    await user.click(screen.getByRole('button', { name: 'Default' }))
    await user.click(screen.getByRole('button', { name: 'Save' }))
    expect(setTripCover).toHaveBeenCalledWith('t1', null)
    expect(onPicked).toHaveBeenCalledWith('t1', null)
  })

  test('says when saving fails, and stays open', async () => {
    vi.mocked(setTripCover).mockRejectedValue(new Error('server down'))
    const { onPicked, user } = await renderPicker(makeTrip({ id: 't1', name: 'Sipadan' }))
    await user.click(screen.getByRole('button', { name: 'Sketch 1' }))
    await user.click(screen.getByRole('button', { name: 'Save' }))
    expect(await screen.findByText("Couldn't save the picture: server down")).toBeInTheDocument()
    expect(onPicked).not.toHaveBeenCalled()
    expect(picked()).toBe('Sketch 1')
  })

  // jsdom puts the dialog's box at 0,0 with no size, so 500,500 is outside it
  test('clicking outside the dialog closes it without saving', async () => {
    const { onClose } = await renderPicker(makeTrip({ id: 't1', name: 'Sipadan' }))
    const dialog = document.querySelector('dialog') as HTMLDialogElement
    fireEvent.mouseDown(dialog, { clientX: 500, clientY: 500 })
    fireEvent.click(dialog, { clientX: 500, clientY: 500 })
    expect(onClose).toHaveBeenCalled()
    expect(setTripCover).not.toHaveBeenCalled()
  })

  test('dragging from inside to outside the dialog does not close it', async () => {
    const { onClose } = await renderPicker(makeTrip({ id: 't1', name: 'Sipadan' }))
    const dialog = document.querySelector('dialog') as HTMLDialogElement
    fireEvent.mouseDown(screen.getByRole('button', { name: 'Sketch 1' }))
    fireEvent.click(dialog, { clientX: 500, clientY: 500 })
    expect(onClose).not.toHaveBeenCalled()
  })

  test("the trip's photos first, then its sketches; one pick from either", async () => {
    vi.mocked(getPhotos).mockResolvedValue([BOAT, TURTLE])
    const { onPicked, user } = await renderPicker(makeTrip({ id: 't1', name: 'Sipadan' }))
    expect(getPhotos).toHaveBeenCalledWith({ tripId: 't1' })
    expect(screen.getByRole('button', { name: /^Photos/ })).toHaveAttribute('aria-pressed', 'true')
    expect(screen.getByRole('button', { name: 'Photo 1' }).querySelector('img')?.getAttribute('src')).toBe(`/dive/pictures/${BOAT.id}/thumb`)

    await user.click(screen.getByRole('button', { name: 'Photo 2' }))
    await user.click(screen.getByRole('button', { name: 'Sketches' }))
    expect(picked()).toBeNull() // the pick is a photo, on the other tab

    await user.click(screen.getByRole('button', { name: 'Save' }))
    expect(setTripCover).toHaveBeenCalledWith('t1', TURTLE.id)
    expect(onPicked).toHaveBeenCalledWith('t1', { id: TURTLE.id })
  })

  test('a photo as the cover opens on the photos, picked and current', async () => {
    vi.mocked(getPhotos).mockResolvedValue([BOAT, TURTLE])
    await renderPicker(makeTrip({ id: 't1', name: 'Sipadan', cover_id: TURTLE.id }))
    expect(screen.getByRole('button', { name: 'Photo 2' })).toHaveAttribute('aria-pressed', 'true')
    expect(screen.getByRole('button', { name: 'Photo 2' })).toHaveTextContent('Current')
  })

  test('a sketch picked on purpose opens on the sketches, even with photos', async () => {
    vi.mocked(getPhotos).mockResolvedValue([BOAT])
    await renderPicker(makeTrip({ id: 't1', name: 'Sipadan', cover_id: CRAB.id }))
    expect(screen.getByRole('button', { name: 'Sketches' })).toHaveAttribute('aria-pressed', 'true')
    expect(screen.getByRole('button', { name: 'Sketch 2' })).toHaveAttribute('aria-pressed', 'true')
  })

  test('a trip with no photos opens on the sketches, and its Photos tab says how to add some', async () => {
    const { user } = await renderPicker(makeTrip({ id: 't1', name: 'Sipadan' }))
    expect(screen.getByRole('button', { name: 'Sketches' })).toHaveAttribute('aria-pressed', 'true')
    await user.click(screen.getByRole('button', { name: 'Photos' }))
    expect(screen.getByText(/No photos in this trip yet/)).toBeInTheDocument()
  })

  test('double-clicking a photo saves it straight away', async () => {
    vi.mocked(getPhotos).mockResolvedValue([BOAT])
    const { onPicked, user } = await renderPicker(makeTrip({ id: 't1', name: 'Sipadan' }))
    await user.dblClick(screen.getByRole('button', { name: 'Photo 1' }))
    expect(setTripCover).toHaveBeenCalledTimes(1)
    expect(onPicked).toHaveBeenCalledWith('t1', { id: BOAT.id })
  })

  // ex. a photo moved out of the trip since: it isn't offered, so the default shows as picked, but the card still shows it
  test("Save with nothing changed keeps the cover, even one it doesn't offer", async () => {
    vi.mocked(getPhotos).mockResolvedValue([BOAT])
    const { onClose, onPicked, user } = await renderPicker(makeTrip({ id: 't1', name: 'Sipadan', cover_id: TURTLE.id }))
    await user.click(screen.getByRole('button', { name: 'Save' }))
    expect(setTripCover).not.toHaveBeenCalled()
    expect(onPicked).not.toHaveBeenCalled()
    expect(onClose).toHaveBeenCalled()
  })

  test("clicking Default on a cover it doesn't offer, then Save, resets it", async () => {
    vi.mocked(getPhotos).mockResolvedValue([BOAT])
    const { onPicked, user } = await renderPicker(makeTrip({ id: 't1', name: 'Sipadan', cover_id: TURTLE.id }))
    await user.click(screen.getByRole('button', { name: 'Sketches' }))
    await user.click(screen.getByRole('button', { name: 'Default' }))
    await user.click(screen.getByRole('button', { name: 'Save' }))
    expect(setTripCover).toHaveBeenCalledWith('t1', null)
    expect(onPicked).toHaveBeenCalledWith('t1', null)
  })

  test('double-clicking the picture already picked saves it', async () => {
    const { user } = await renderPicker(makeTrip({ id: 't1', name: 'Sipadan', cover_id: CRAB.id }))
    await user.dblClick(screen.getByRole('button', { name: 'Sketch 2' }))
    expect(setTripCover).toHaveBeenCalledWith('t1', CRAB.id)
  })

  test('picking the default for a cover it does offer saves it', async () => {
    const { user } = await renderPicker(makeTrip({ id: 't1', name: 'Sipadan', cover_id: CRAB.id }))
    await user.click(screen.getByRole('button', { name: 'Default' }))
    await user.click(screen.getByRole('button', { name: 'Save' }))
    expect(setTripCover).toHaveBeenCalledWith('t1', null)
  })

  test("photos that won't load: said on the Photos tab, and a sketch can still be picked and saved", async () => {
    vi.mocked(getPhotos).mockRejectedValue(new Error('server down'))
    const { user } = await renderPicker(makeTrip({ id: 't1', name: 'Sipadan' }))
    expect(screen.getByRole('button', { name: 'Sketches' })).toHaveAttribute('aria-pressed', 'true')

    await user.click(screen.getByRole('button', { name: 'Sketch 1' }))
    await user.click(screen.getByRole('button', { name: 'Save' }))
    expect(setTripCover).toHaveBeenCalledWith('t1', MANTA.id)

    await user.click(screen.getByRole('button', { name: 'Photos' }))
    expect(screen.getByText("Couldn't load the trip's photos: server down")).toBeInTheDocument()
  })

  test('Cancel closes without saving', async () => {
    const { onClose, user } = await renderPicker(makeTrip({ id: 't1', name: 'Sipadan' }))
    await user.click(screen.getByRole('button', { name: 'Sketch 1' }))
    await user.click(screen.getByRole('button', { name: 'Cancel' }))
    expect(onClose).toHaveBeenCalled()
    expect(setTripCover).not.toHaveBeenCalled()
  })
})
