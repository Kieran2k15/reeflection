// @vitest-environment jsdom
import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { createMemoryRouter, RouterProvider } from 'react-router'
import { beforeEach, describe, expect, test, vi } from 'vitest'
import { getDive, updateDive, type Dive } from '../api'
import { makeDive } from '../test/fixtures'
import DiveDetailsEditor from './DiveDetailsEditor'

vi.mock('../api', () => ({ getDive: vi.fn(), updateDive: vi.fn() }))

// From a dive computer: only its details can be changed
const SCANNED = makeDive({ id: 'd1', boat: 'Spectre', suit: '7mm', hood: true, visibility_m: 24.4 })

// Read from a logbook page: its basics too
const LOGBOOK = makeDive({ id: 'd2', format: 'logbook', dive_date: '2019-10-27', dive_time: '10:05:00', duration_seconds: 1340, max_depth_m: 9.3, min_temp_c: 15, water_type: 'salt' })

beforeEach(() => {
  vi.mocked(updateDive).mockReset().mockResolvedValue(undefined)
  vi.mocked(getDive).mockReset().mockResolvedValue({ ...SCANNED, boat: null, suit: 'dry_suit' })
})

// In a data router, which the leave warning needs
function renderEditor(dive: Dive) {
  const onChange = vi.fn()
  const router = createMemoryRouter([{ path: '/', element: <DiveDetailsEditor dive={dive} onChange={onChange} /> }])
  render(<RouterProvider router={router} />)
  return { onChange, user: userEvent.setup() }
}

describe('DiveDetailsEditor', () => {

  test('edits start from the saved details, and save them all, then read the dive again', async () => {
    const { onChange, user } = renderEditor(SCANNED)
    expect(screen.getByText('Spectre')).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'Edit details' }))
    expect(screen.getByLabelText('Boat')).toHaveValue('Spectre')
    expect(screen.getByLabelText('Visibility estimate (m)')).toHaveValue('24.4')
    expect(screen.getByRole('checkbox', { name: 'Hood' })).toBeChecked()

    await user.clear(screen.getByLabelText('Boat'))
    await user.click(within(screen.getByRole('group', { name: 'Suit' })).getByRole('button', { name: 'Dry suit' }))
    await user.click(screen.getByRole('button', { name: 'Save' }))

    // Everything, so the cleared boat is left out and the API clears it
    expect(updateDive).toHaveBeenCalledWith('d1', { details: { suit: 'dry_suit', hood: true, visibility_m: 24.4 } })
    expect(onChange).toHaveBeenCalledWith(expect.objectContaining({ suit: 'dry_suit', boat: null }))
    expect(screen.getByRole('button', { name: 'Edit details' })).toBeInTheDocument()
  })

  test('a number that is not one says which, and saves nothing', async () => {
    const { user } = renderEditor(SCANNED)
    await user.click(screen.getByRole('button', { name: 'Edit details' }))
    await user.type(screen.getByLabelText('Weight (kg)'), 'lots')
    await user.click(screen.getByRole('button', { name: 'Save' }))

    expect(screen.getByRole('alert')).toHaveTextContent('Enter the weight in kg as a number')
    expect(updateDive).not.toHaveBeenCalled()
  })

  test('cancel goes back to the list, unchanged', async () => {
    const { user } = renderEditor(SCANNED)
    await user.click(screen.getByRole('button', { name: 'Edit details' }))
    await user.clear(screen.getByLabelText('Boat'))
    await user.click(screen.getByRole('button', { name: 'Cancel' }))

    expect(screen.getByText('Spectre')).toBeInTheDocument()
    expect(updateDive).not.toHaveBeenCalled()
  })

  test('a failed save keeps the edits and says why', async () => {
    vi.mocked(updateDive).mockRejectedValue(new Error('suit must be one of ...'))
    const { user } = renderEditor(SCANNED)
    await user.click(screen.getByRole('button', { name: 'Edit details' }))
    await user.click(screen.getByRole('button', { name: 'Save' }))

    expect(screen.getByRole('alert')).toHaveTextContent("Couldn't save the changes: suit must be one of ...")
    expect(screen.getByLabelText('Boat')).toHaveValue('Spectre')
  })

  test("a dive from a dive computer: its date and depth aren't offered, they're its file's", async () => {
    const { user } = renderEditor(SCANNED)
    await user.click(screen.getByRole('button', { name: 'Edit details' }))
    expect(screen.queryByLabelText('Date')).not.toBeInTheDocument()
  })

  test('a scanned dive: its basics are offered too, saved with the details', async () => {
    const { user } = renderEditor(LOGBOOK)
    await user.click(screen.getByRole('button', { name: 'Edit dive' }))
    expect(screen.getByLabelText('Date')).toHaveValue('2019-10-27')
    expect(screen.getByLabelText('Time in')).toHaveValue('10:05')
    expect(screen.getByLabelText('Dive time (min)')).toHaveValue('22.3')

    await user.clear(screen.getByLabelText('Max depth (m)'))
    await user.type(screen.getByLabelText('Max depth (m)'), '12.5')
    await user.click(screen.getByRole('button', { name: 'Save' }))

    expect(updateDive).toHaveBeenCalledWith('d2', {
      basics: { dive_date: '2019-10-27', dive_time: '10:05:00', duration_seconds: 1340, max_depth_m: 12.5, min_temp_c: 15, water_type: 'salt' },
      details: {},
    })
  })

  test('an unchanged time keeps its seconds', async () => {
    const { user } = renderEditor({ ...LOGBOOK, dive_time: '10:05:37' })
    await user.click(screen.getByRole('button', { name: 'Edit dive' }))
    expect(screen.getByLabelText('Time in')).toHaveValue('10:05')

    await user.clear(screen.getByLabelText('Max depth (m)'))
    await user.type(screen.getByLabelText('Max depth (m)'), '12.5')
    await user.click(screen.getByRole('button', { name: 'Save' }))
    expect(updateDive).toHaveBeenCalledWith('d2', expect.objectContaining({ basics: expect.objectContaining({ dive_time: '10:05:37' }) }))
  })

  test("a scanned dive's water type is with the conditions, once, and saved with the basics", async () => {
    const { user } = renderEditor(LOGBOOK)
    await user.click(screen.getByRole('button', { name: 'Edit dive' }))

    // One Salt/Fresh group, in the Conditions section
    expect(screen.getAllByRole('group', { name: 'Water type' })).toHaveLength(1)
    const conditions = screen.getByRole('heading', { name: 'Conditions' }).closest('section')!
    expect(within(conditions).getByRole('group', { name: 'Water type' })).toBeInTheDocument()

    await user.click(within(conditions).getByRole('button', { name: 'Fresh' }))
    await user.click(screen.getByRole('button', { name: 'Save' }))
    expect(updateDive).toHaveBeenCalledWith('d2', expect.objectContaining({ basics: expect.objectContaining({ water_type: 'fresh' }) }))
  })

  test("a scanned dive's basics with a problem say so, and save nothing", async () => {
    const { user } = renderEditor(LOGBOOK)
    await user.click(screen.getByRole('button', { name: 'Edit dive' }))
    await user.clear(screen.getByLabelText('Max depth (m)'))
    await user.click(screen.getByRole('button', { name: 'Save' }))

    expect(screen.getByRole('alert')).toHaveTextContent('Enter the max depth in metres')
    expect(updateDive).not.toHaveBeenCalled()
  })
})
