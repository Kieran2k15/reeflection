// @vitest-environment jsdom
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, test, vi } from 'vitest'
import { batchUpdateDives, listDives } from '../api'
import { makeDive } from '../test/fixtures'
import AddDivesDialog from './AddDivesDialog'

vi.mock('../api', () => ({ batchUpdateDives: vi.fn(), listDives: vi.fn() }))

// Adding to Sipadan: a dive already in it, one in another trip, and two in no trip
const DIVES = [
  makeDive({ id: 'd-here', location: 'Barracuda Point', trip_id: 't-sipadan' }),
  makeDive({ id: 'd-other', location: 'Cape Kri', trip_id: 't-raja' }),
  makeDive({ id: 'd-free1', location: 'Mabul' }),
  makeDive({ id: 'd-free2', location: 'Kapalai' }),
]

beforeEach(() => {
  vi.mocked(listDives).mockReset().mockResolvedValue(DIVES)
  vi.mocked(batchUpdateDives).mockReset().mockResolvedValue(1)
})

async function renderDialog() {
  const onClose = vi.fn()
  const onAdded = vi.fn()
  render(<AddDivesDialog tripId="t-sipadan" open onClose={onClose} onAdded={onAdded} />)
  await screen.findByText('Mabul')
  return { onClose, onAdded, user: userEvent.setup() }
}

describe('AddDivesDialog', () => {

  test("lists dives in no trip, never this trip's own", async () => {
    const { user } = await renderDialog()
    expect(screen.queryByText('Cape Kri')).not.toBeInTheDocument()
    expect(screen.queryByText('Barracuda Point')).not.toBeInTheDocument()

    // Dives from other trips can be moved here, once asked for. This trip's own still aren't listed
    await user.click(screen.getByLabelText('Show dives already in a trip'))
    expect(screen.getByText('Cape Kri')).toBeInTheDocument()
    expect(screen.queryByText('Barracuda Point')).not.toBeInTheDocument()
  })

  test('adds the picked dives to the trip', async () => {
    const { user, onAdded } = await renderDialog()
    await user.click(screen.getByText('Mabul'))
    await user.click(screen.getByText('Kapalai'))
    await user.click(screen.getByRole('button', { name: 'Add 2 dives' }))
    expect(batchUpdateDives).toHaveBeenCalledWith(['d-free1', 'd-free2'], { trip_id: 't-sipadan' })
    expect(onAdded).toHaveBeenCalled()
  })

  test('shift-click works here too', async () => {
    const { user } = await renderDialog()
    await user.click(screen.getByText('Mabul'))
    await user.keyboard('{Shift>}')
    await user.click(screen.getByText('Kapalai'))
    await user.keyboard('{/Shift}')
    expect(screen.getByRole('button', { name: 'Add 2 dives' })).toBeInTheDocument()
  })

  test('asks for at least one dive', async () => {
    const { user, onAdded } = await renderDialog()
    await user.click(screen.getByRole('button', { name: 'Add dives' }))
    expect(screen.getByText('Pick at least one dive')).toBeInTheDocument()
    expect(batchUpdateDives).not.toHaveBeenCalled()
    expect(onAdded).not.toHaveBeenCalled()
  })

  // Clicking Add after the list failed to load keeps the load error, rather than asking to pick a dive
  test('Add does nothing until the dives have loaded', async () => {
    vi.mocked(listDives).mockRejectedValue(new Error('server down'))
    const onAdded = vi.fn()
    render(<AddDivesDialog tripId="t-sipadan" open onClose={vi.fn()} onAdded={onAdded} />)
    expect(await screen.findByText('server down')).toBeInTheDocument()

    await userEvent.setup().click(screen.getByRole('button', { name: 'Add dives' }))
    expect(screen.getByText('server down')).toBeInTheDocument()
    expect(screen.queryByText('Pick at least one dive')).not.toBeInTheDocument()
    expect(batchUpdateDives).not.toHaveBeenCalled()
    expect(onAdded).not.toHaveBeenCalled()
  })

  test('a failure stays open with the error', async () => {
    vi.mocked(batchUpdateDives).mockRejectedValue(new Error('server down'))
    const { user, onAdded } = await renderDialog()
    await user.click(screen.getByText('Mabul'))
    await user.click(screen.getByRole('button', { name: 'Add 1 dive' }))
    expect(await screen.findByText("Couldn't add the dives: server down")).toBeInTheDocument()
    expect(onAdded).not.toHaveBeenCalled()
  })
})
