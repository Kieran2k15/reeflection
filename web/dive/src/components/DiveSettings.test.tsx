// @vitest-environment jsdom
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter, Route, Routes } from 'react-router'
import { beforeEach, describe, expect, test, vi } from 'vitest'
import { deleteDive, getDive, reprocessDive, updateDive } from '../api'
import { makeDive } from '../test/fixtures'
import DiveSettings from './DiveSettings'

vi.mock('../api', () => ({ deleteDive: vi.fn(), getDive: vi.fn(), reprocessDive: vi.fn(), updateDive: vi.fn() }))

const DIVE = makeDive({ id: 'd1', location: 'Cozumel' })

beforeEach(() => {
  vi.mocked(getDive).mockReset()
  vi.mocked(reprocessDive).mockReset().mockResolvedValue({ files: 1, dives: 2, failed: 0 })
  vi.mocked(updateDive).mockReset().mockResolvedValue(undefined)
  vi.mocked(deleteDive).mockReset().mockResolvedValue(undefined)
})

// The Settings tab, with a spy for the updated dive
async function openSettings() {
  const onChange = vi.fn()
  render(
    <MemoryRouter initialEntries={['/dives/d1']}>
      <Routes>
        <Route path="/dives/:id" element={<DiveSettings dive={DIVE} onChange={onChange} />} />
        <Route path="/dives" element={<p>Dives list</p>} />
      </Routes>
    </MemoryRouter>,
  )
  const user = userEvent.setup()
  return { onChange, user }
}

describe('DiveSettings', () => {

  test.each(['manual', 'logbook'])('no Re-process for a %s dive, which has no dive computer file', async (format) => {
    render(<MemoryRouter><DiveSettings dive={makeDive({ id: 'd2', format })} onChange={vi.fn()} /></MemoryRouter>)
    expect(screen.getByText('Exclude from stats')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Re-process this dive' })).not.toBeInTheDocument()
  })

  // ex. a dive saved before the analysis learned about the computer's ascent alerts
  test('Re-process reads the dive again and shows it', async () => {
    const updated = { ...DIVE, highlights: [{ kind: 'ascent' as const, level: 'critical' as const, start_s: 1808, end_s: 1833, start_depth_m: 14.3, end_depth_m: 11.2 }] }
    vi.mocked(getDive).mockResolvedValue(updated)
    const { onChange, user } = await openSettings()

    await user.click(screen.getByRole('button', { name: 'Re-process this dive' }))
    expect(reprocessDive).toHaveBeenCalledWith('d1')
    expect(onChange).toHaveBeenCalledWith(updated)
    expect(await screen.findByRole('button', { name: 'Re-process this dive' })).toBeEnabled()
  })

  // The dive was re-processed, so don't suggest doing it again
  test('re-processed, but the reload failed: says the changes need a page reload', async () => {
    vi.mocked(getDive).mockRejectedValue(new Error('server down'))
    const { onChange, user } = await openSettings()

    await user.click(screen.getByRole('button', { name: 'Re-process this dive' }))
    expect(await screen.findByText('Re-processed. Reload the page to see the changes')).toBeInTheDocument()
    expect(screen.queryByText(/Couldn't re-process/)).not.toBeInTheDocument()
    expect(onChange).not.toHaveBeenCalled()
  })

  test('a failed re-process says so', async () => {
    vi.mocked(reprocessDive).mockRejectedValue(new Error('could not re-process this dive'))
    const { onChange, user } = await openSettings()

    await user.click(screen.getByRole('button', { name: 'Re-process this dive' }))
    expect(await screen.findByText("Couldn't re-process: could not re-process this dive")).toBeInTheDocument()
    expect(onChange).not.toHaveBeenCalled()
  })

  test('Exclude from stats saves, then shows the dive excluded', async () => {
    const { onChange, user } = await openSettings()
    await user.click(screen.getByRole('checkbox', { name: /Exclude from stats/ }))
    expect(updateDive).toHaveBeenCalledWith('d1', { exclude_from_stats: true })
    expect(onChange).toHaveBeenCalledWith({ ...DIVE, exclude_from_stats: true })
  })

  test('Delete dive asks first, deletes, then goes to the dives list', async () => {
    const { user } = await openSettings()
    await user.click(screen.getByRole('button', { name: 'Delete dive' }))

    // Asked first: nothing deleted yet
    expect(screen.getByText('Delete this dive?')).toBeInTheDocument()
    expect(deleteDive).not.toHaveBeenCalled()

    await user.click(screen.getByRole('button', { name: 'Delete' }))
    expect(deleteDive).toHaveBeenCalledWith('d1')
    expect(await screen.findByText('Dives list')).toBeInTheDocument()
  })

  test('Delete dive, cancelled: nothing deleted, still on the dive', async () => {
    const { user } = await openSettings()
    await user.click(screen.getByRole('button', { name: 'Delete dive' }))
    await user.click(screen.getByRole('button', { name: 'Cancel' }))
    expect(deleteDive).not.toHaveBeenCalled()
    expect(screen.queryByText('Dives list')).not.toBeInTheDocument()
  })

  test("a delete that fails says so, and stays on the dive", async () => {
    vi.mocked(deleteDive).mockRejectedValue(new Error('server down'))
    const { user } = await openSettings()
    await user.click(screen.getByRole('button', { name: 'Delete dive' }))
    await user.click(screen.getByRole('button', { name: 'Delete' }))
    expect(await screen.findByText("Couldn't delete the dive: server down")).toBeInTheDocument()
    expect(screen.queryByText('Dives list')).not.toBeInTheDocument()
  })
})
