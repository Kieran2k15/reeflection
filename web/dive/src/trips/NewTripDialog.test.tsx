// @vitest-environment jsdom
import { fireEvent, render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, test, vi } from 'vitest'
import { batchUpdateDives, createTrip, getTrip, listDives, renameTrip } from '../api'
import { makeDive, makeTrip } from '../test/fixtures'
import NewTripDialog from './NewTripDialog'

vi.mock('../api', () => ({
  batchUpdateDives: vi.fn(),
  createTrip: vi.fn(),
  getTrip: vi.fn(),
  listDives: vi.fn(),
  renameTrip: vi.fn(),
}))

// Six dives, newest first like the API sends them. The last one is in a trip already
const DIVES = [
  makeDive({ id: 'd1', location: 'Dive 1', dive_date: '2026-05-16', dive_time: '08:00:00' }),
  makeDive({ id: 'd2', location: 'Dive 2', dive_date: '2026-05-15', dive_time: '08:00:00' }),
  makeDive({ id: 'd3', location: 'Dive 3', dive_date: '2026-05-14', dive_time: '08:00:00' }),
  makeDive({ id: 'd4', location: 'Dive 4', dive_date: '2026-05-13', dive_time: '08:00:00' }),
  makeDive({ id: 'd5', location: 'Dive 5', dive_date: '2026-05-12', dive_time: '08:00:00' }),
  makeDive({ id: 'd6', location: 'Dive 6', dive_date: '2026-05-11', dive_time: '08:00:00', trip_id: 't-old' }),
]

const BONAIRE = makeTrip({ id: 't-bonaire', name: 'Bonaire' })

beforeEach(() => {
  vi.mocked(listDives).mockReset().mockResolvedValue(DIVES)
  vi.mocked(createTrip).mockReset().mockResolvedValue(BONAIRE)
  vi.mocked(batchUpdateDives).mockReset().mockResolvedValue(1)
  vi.mocked(getTrip).mockReset().mockResolvedValue({ ...BONAIRE, dive_count: 1 })
  vi.mocked(renameTrip).mockReset().mockResolvedValue(undefined)
})

async function renderDialog() {
  const onClose = vi.fn()
  const onCreated = vi.fn()
  render(<NewTripDialog open onClose={onClose} onCreated={onCreated} />)
  await screen.findByText('Dive 1')
  return { onClose, onCreated, user: userEvent.setup() }
}

// Which dives are ticked, in list order, ex. ['Dive 2', 'Dive 3']
function picked(): string[] {
  return screen.getAllByRole('listitem')
    .filter((item) => within(item).getByRole('checkbox').matches(':checked'))
    .map((item) => within(item).getByText(/^Dive \d/).textContent ?? '')
}

describe('NewTripDialog', () => {

  // Closed and opened again before the first list came back: only the second opening's list shows
  test('ignores a slow list from an earlier opening', async () => {
    let finishFirst: (dives: typeof DIVES) => void = () => {}
    vi.mocked(listDives)
      .mockReturnValueOnce(new Promise((resolve) => { finishFirst = resolve }))
      .mockResolvedValueOnce(DIVES.slice(0, 2))

    const { rerender } = render(<NewTripDialog open onClose={vi.fn()} onCreated={vi.fn()} />)
    rerender(<NewTripDialog open={false} onClose={vi.fn()} onCreated={vi.fn()} />)
    rerender(<NewTripDialog open onClose={vi.fn()} onCreated={vi.fn()} />)
    await screen.findByText('Dive 2')

    finishFirst(DIVES)
    await new Promise((resolve) => setTimeout(resolve, 0))
    expect(screen.queryByText('Dive 5')).not.toBeInTheDocument()
  })

  // A stray click shouldn't lose a half-typed name. jsdom puts the dialog at 0,0 with no size, so 500,500 is outside it
  test('clicking outside the dialog does not close it', async () => {
    const { onClose, onCreated } = await renderDialog()
    const dialog = document.querySelector('dialog') as HTMLDialogElement
    fireEvent.mouseDown(dialog, { clientX: 500, clientY: 500 })
    fireEvent.click(dialog, { clientX: 500, clientY: 500 })
    expect(onClose).not.toHaveBeenCalled()
    expect(onCreated).not.toHaveBeenCalled()
  })

  test('hides dives already in a trip until unchecked', async () => {
    const { user } = await renderDialog()
    expect(screen.queryByText('Dive 6')).not.toBeInTheDocument()
    await user.click(screen.getByLabelText('Hide dives already in a trip'))
    expect(screen.getByText('Dive 6')).toBeInTheDocument()
  })

  test('shows how to pick a range, and keeps showing it as dives are picked', async () => {
    const { user } = await renderDialog()
    expect(screen.getByText(/hold/)).toHaveTextContent('Tip: hold Shift to pick a range')
    await user.click(screen.getByText('Dive 2'))
    await user.click(screen.getByText('Dive 3'))
    expect(screen.getByText(/hold/)).toBeInTheDocument()
  })

  test('shift-click picks every dive in between', async () => {
    const { user } = await renderDialog()
    await user.click(screen.getByText('Dive 2'))
    await user.keyboard('{Shift>}')
    await user.click(screen.getByText('Dive 4'))
    await user.keyboard('{/Shift}')
    expect(picked()).toEqual(['Dive 2', 'Dive 3', 'Dive 4'])
    expect(screen.getByText(/3 dives selected/)).toBeInTheDocument()
  })

  test('shift-click works upwards too', async () => {
    const { user } = await renderDialog()
    await user.click(screen.getByText('Dive 5'))
    await user.keyboard('{Shift>}')
    await user.click(screen.getByText('Dive 3'))
    await user.keyboard('{/Shift}')
    expect(picked()).toEqual(['Dive 3', 'Dive 4', 'Dive 5'])
  })

  test('shift-click on a picked dive unpicks the range', async () => {
    const { user } = await renderDialog()
    await user.click(screen.getByText('Dive 1'))
    await user.keyboard('{Shift>}')
    await user.click(screen.getByText('Dive 5'))
    await user.keyboard('{/Shift}')
    await user.keyboard('{Shift>}')
    await user.click(screen.getByText('Dive 3'))
    await user.keyboard('{/Shift}')
    expect(picked()).toEqual(['Dive 1', 'Dive 2'])
  })

  test('a plain click only changes that dive', async () => {
    const { user } = await renderDialog()
    await user.click(screen.getByText('Dive 2'))
    await user.click(screen.getByText('Dive 4'))
    expect(picked()).toEqual(['Dive 2', 'Dive 4'])
  })

  test('creates the trip with the picked dives in it', async () => {
    const { user, onCreated } = await renderDialog()
    await user.type(screen.getByLabelText('Trip name'), ' Bonaire ')
    await user.click(screen.getByText('Dive 1'))
    await user.click(screen.getByRole('button', { name: 'Add trip' }))
    expect(createTrip).toHaveBeenCalledWith('Bonaire')
    expect(batchUpdateDives).toHaveBeenCalledWith(['d1'], { trip_id: 't-bonaire' })
    expect(onCreated).toHaveBeenCalledWith({ ...BONAIRE, dive_count: 1 })
  })

  test('Add trip is greyed out until a name is typed', async () => {
    const { user } = await renderDialog()
    expect(screen.getByRole('button', { name: 'Add trip' })).toBeDisabled()

    // Spaces aren't a name, and Enter does nothing without one
    await user.type(screen.getByRole('textbox', { name: 'Trip name' }), '   {Enter}')
    expect(screen.getByRole('button', { name: 'Add trip' })).toBeDisabled()
    expect(createTrip).not.toHaveBeenCalled()

    await user.type(screen.getByRole('textbox', { name: 'Trip name' }), 'Bonaire')
    expect(screen.getByRole('button', { name: 'Add trip' })).toBeEnabled()
  })

  // The trip and its dives are saved, so a failed read back still shows the trip as created
  test('a failed read back still reports the new trip', async () => {
    vi.mocked(getTrip).mockRejectedValueOnce(new Error('server down'))
    const { user, onCreated } = await renderDialog()
    await user.type(screen.getByLabelText('Trip name'), 'Bonaire')
    await user.click(screen.getByText('Dive 1'))
    await user.click(screen.getByRole('button', { name: 'Add trip' }))
    expect(onCreated).toHaveBeenCalledWith(BONAIRE)
    expect(screen.queryByText(/Couldn't add the trip/)).not.toBeInTheDocument()
  })

  // Adding the dives failed after the trip was made: trying again mustn't make a second trip
  test('trying again after a failure reuses the trip', async () => {
    vi.mocked(batchUpdateDives).mockRejectedValueOnce(new Error('server down'))
    const { user, onCreated } = await renderDialog()
    await user.type(screen.getByLabelText('Trip name'), 'Bonaire')
    await user.click(screen.getByText('Dive 1'))
    await user.click(screen.getByRole('button', { name: 'Add trip' }))
    expect(await screen.findByText("Couldn't add the trip: server down")).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'Add trip' }))
    expect(createTrip).toHaveBeenCalledTimes(1)
    expect(batchUpdateDives).toHaveBeenCalledTimes(2)
    expect(onCreated).toHaveBeenCalled()
  })

  test('trying again with a new name renames the trip', async () => {
    vi.mocked(batchUpdateDives).mockRejectedValueOnce(new Error('server down'))
    const { user } = await renderDialog()
    await user.type(screen.getByLabelText('Trip name'), 'Bonaire')
    await user.click(screen.getByText('Dive 1'))
    await user.click(screen.getByRole('button', { name: 'Add trip' }))
    await screen.findByText("Couldn't add the trip: server down")

    await user.type(screen.getByLabelText('Trip name'), ' 2026')
    await user.click(screen.getByRole('button', { name: 'Add trip' }))
    expect(createTrip).toHaveBeenCalledTimes(1)
    expect(renameTrip).toHaveBeenCalledWith('t-bonaire', 'Bonaire 2026')
  })

  // The trip was made, so the Trips page has to load it, even if its dives weren't added
  test('Cancel after a failure still reports the trip', async () => {
    vi.mocked(batchUpdateDives).mockRejectedValueOnce(new Error('server down'))
    const { user, onCreated, onClose } = await renderDialog()
    await user.type(screen.getByLabelText('Trip name'), 'Bonaire')
    await user.click(screen.getByText('Dive 1'))
    await user.click(screen.getByRole('button', { name: 'Add trip' }))
    await screen.findByText("Couldn't add the trip: server down")

    await user.click(screen.getByRole('button', { name: 'Cancel' }))
    expect(onCreated).toHaveBeenCalledWith(BONAIRE)
    expect(onClose).not.toHaveBeenCalled()
  })

  test('Cancel before saving just closes', async () => {
    const { user, onCreated, onClose } = await renderDialog()
    await user.click(screen.getByRole('button', { name: 'Cancel' }))
    expect(onClose).toHaveBeenCalled()
    expect(onCreated).not.toHaveBeenCalled()
  })
})
