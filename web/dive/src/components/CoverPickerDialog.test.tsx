// @vitest-environment jsdom
import { fireEvent, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, test, vi } from 'vitest'
import { getPictures, setTripCover, type Picture, type Trip } from '../api'
import { makeTrip } from '../test/fixtures'
import { defaultPicture } from '../tripCovers'
import CoverPickerDialog from './CoverPickerDialog'

vi.mock('../api', () => ({
  getPictures: vi.fn(),
  setTripCover: vi.fn(),
}))

// Two built-in drawings (the manta and the crab), one whose drawing is gone from the web app, and a photo (no drawing yet)
const MANTA: Picture = { id: 'da26e91d-7be0-f7bb-b7c1-f06f8f5acd24' }
const CRAB: Picture = { id: '5a39065d-3c53-235b-3e3e-207486b638ae' }
const GONE: Picture = { id: '00000000-0000-4000-8000-000000000001' }
const PHOTO: Picture = { id: '00000000-0000-4000-8000-000000000002' }

beforeEach(() => {
  vi.mocked(getPictures).mockReset().mockResolvedValue([MANTA, CRAB, GONE, PHOTO])
  vi.mocked(setTripCover).mockReset().mockResolvedValue(undefined)
})

// Opens the picker for a trip and waits for the pictures
async function renderPicker(trip: Trip) {
  const onClose = vi.fn()
  const onPicked = vi.fn()
  render(<CoverPickerDialog trip={trip} onClose={onClose} onPicked={onPicked} />)
  await screen.findByRole('button', { name: 'Picture 1' })
  return { onClose, onPicked, user: userEvent.setup() }
}

// The label of the picture that shows as picked, ex. 'Picture 1'
function picked(): string | null {
  return screen.getAllByRole('button', { pressed: true })[0]?.getAttribute('aria-label') ?? null
}

describe('CoverPickerDialog', () => {

  test('offers the default and the pictures it can draw, with the current one picked', async () => {
    await renderPicker(makeTrip({ id: 't1', name: 'Sipadan', cover_id: MANTA.id }))
    const options = [...document.querySelectorAll('.cover-option')].map((option) => option.getAttribute('aria-label'))
    expect(options).toEqual(['Default', 'Picture 1', 'Picture 2'])
    expect(picked()).toBe('Picture 1')
  })

  test('a trip with no picture picked shows the default as picked', async () => {
    await renderPicker(makeTrip({ id: 't1', name: 'Sipadan' }))
    expect(picked()).toBe('Default')
  })

  test("the trip's default drawing is only offered once, as the default", async () => {
    const usual = defaultPicture('t1')
    expect([MANTA.id, CRAB.id]).not.toContain(usual)
    vi.mocked(getPictures).mockResolvedValue([MANTA, { id: usual }, CRAB])

    await renderPicker(makeTrip({ id: 't1', name: 'Sipadan', cover_id: usual }))
    const options = [...document.querySelectorAll('.cover-option')].map((option) => option.getAttribute('aria-label'))
    expect(options).toEqual(['Default', 'Picture 1', 'Picture 2'])
    expect(picked()).toBe('Default')
  })

  // Clicking another picture moves the highlight, but "Current" stays on the saved one until it's saved
  test('marks the saved picture as current', async () => {
    const { user } = await renderPicker(makeTrip({ id: 't1', name: 'Sipadan', cover_id: CRAB.id }))
    const current = (): string[] => [...document.querySelectorAll('.cover-option')]
      .filter((option) => option.textContent?.includes('Current'))
      .map((option) => option.getAttribute('aria-label') ?? '')
    expect(current()).toEqual(['Picture 2'])

    await user.click(screen.getByRole('button', { name: 'Picture 1' }))
    expect(current()).toEqual(['Picture 2'])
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
    vi.mocked(getPictures).mockReturnValue(new Promise(() => {}))
    render(<CoverPickerDialog trip={makeTrip({ id: 't1', name: 'Sipadan' })} onClose={vi.fn()} onPicked={vi.fn()} />)
    expect(screen.getByText('Loading pictures...')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Save' })).toBeDisabled()
    expect(screen.getByRole('button', { name: 'Cancel' })).toBeEnabled()
  })

  // Save stays off so it can't reset the trip to the default, but the dialog can still be closed
  test('says when the pictures could not be loaded, and can still be closed', async () => {
    vi.mocked(getPictures).mockRejectedValue(new Error('server down'))
    const onClose = vi.fn()
    render(<CoverPickerDialog trip={makeTrip({ id: 't1', name: 'Sipadan' })} onClose={onClose} onPicked={vi.fn()} />)
    expect(await screen.findByText("Couldn't load the pictures: server down")).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Save' })).toBeDisabled()

    await userEvent.setup().click(screen.getByRole('button', { name: 'Cancel' }))
    expect(onClose).toHaveBeenCalled()
  })

  test('saves the picked picture by its ID', async () => {
    const { onPicked, user } = await renderPicker(makeTrip({ id: 't1', name: 'Sipadan' }))
    await user.click(screen.getByRole('button', { name: 'Picture 1' }))
    expect(picked()).toBe('Picture 1')
    expect(setTripCover).not.toHaveBeenCalled()

    await user.click(screen.getByRole('button', { name: 'Save' }))
    expect(setTripCover).toHaveBeenCalledWith('t1', MANTA.id)
    expect(onPicked).toHaveBeenCalledWith('t1', MANTA)
  })

  test('double-clicking a picture saves it straight away, once', async () => {
    const { onPicked, user } = await renderPicker(makeTrip({ id: 't1', name: 'Sipadan' }))
    await user.dblClick(screen.getByRole('button', { name: 'Picture 2' }))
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
    await user.click(screen.getByRole('button', { name: 'Picture 1' }))
    await user.click(screen.getByRole('button', { name: 'Save' }))
    expect(await screen.findByText("Couldn't save the picture: server down")).toBeInTheDocument()
    expect(onPicked).not.toHaveBeenCalled()
    expect(picked()).toBe('Picture 1')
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
    fireEvent.mouseDown(screen.getByRole('button', { name: 'Picture 1' }))
    fireEvent.click(dialog, { clientX: 500, clientY: 500 })
    expect(onClose).not.toHaveBeenCalled()
  })

  test('Cancel closes without saving', async () => {
    const { onClose, user } = await renderPicker(makeTrip({ id: 't1', name: 'Sipadan' }))
    await user.click(screen.getByRole('button', { name: 'Picture 1' }))
    await user.click(screen.getByRole('button', { name: 'Cancel' }))
    expect(onClose).toHaveBeenCalled()
    expect(setTripCover).not.toHaveBeenCalled()
  })
})
