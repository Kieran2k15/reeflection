// @vitest-environment jsdom
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, test, vi } from 'vitest'
import { getDive, reprocessDive, updateDive } from '../api'
import { makeDive } from '../test/fixtures'
import DiveSettings from './DiveSettings'

vi.mock('../api', () => ({ getDive: vi.fn(), reprocessDive: vi.fn(), updateDive: vi.fn() }))

const DIVE = makeDive({ id: 'd1', location: 'Cozumel' })

beforeEach(() => {
  vi.mocked(getDive).mockReset()
  vi.mocked(reprocessDive).mockReset().mockResolvedValue({ files: 1, dives: 2, failed: 0 })
  vi.mocked(updateDive).mockReset().mockResolvedValue(undefined)
})

// The gear's menu, open, with a spy for the updated dive
async function openSettings() {
  const onChange = vi.fn()
  render(<DiveSettings dive={DIVE} onChange={onChange} />)
  const user = userEvent.setup()
  await user.click(screen.getByRole('button', { name: 'Dive settings' }))
  return { onChange, user }
}

describe('DiveSettings', () => {

  test('no Re-process for a dive entered by hand, which has no file', async () => {
    render(<DiveSettings dive={makeDive({ id: 'd2', format: 'manual' })} onChange={vi.fn()} />)
    await userEvent.setup().click(screen.getByRole('button', { name: 'Dive settings' }))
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
    expect(screen.queryByRole('button', { name: 'Re-process this dive' })).not.toBeInTheDocument()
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

  test('a failed re-process says so, and stays open', async () => {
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
})
