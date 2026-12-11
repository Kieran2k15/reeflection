// @vitest-environment jsdom
import { act, renderHook, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, test, vi } from 'vitest'
import { listDives } from './api'
import { makeDive } from './test/fixtures'
import { useDiveList } from './useDiveList'

vi.mock('./api', () => ({ listDives: vi.fn(), updateDive: vi.fn() }))

beforeEach(() => {
  vi.mocked(listDives).mockReset()
})

describe('useDiveList', () => {

  test('loads the dives, then reload loads them again and clears the checks', async () => {
    vi.mocked(listDives).mockResolvedValueOnce([makeDive({ id: 'd1' }), makeDive({ id: 'd2' })]).mockResolvedValueOnce([makeDive({ id: 'd2' })])
    const { result } = renderHook(() => useDiveList())
    await waitFor(() => expect(result.current.dives).toHaveLength(2))

    act(() => result.current.toggleOne('d1'))
    expect(result.current.selected).toEqual(new Set(['d1']))

    await act(() => result.current.reload())
    expect(result.current.dives?.map((dive) => dive.id)).toEqual(['d2'])
    expect(result.current.selected.size).toBe(0)
  })

  // The save or delete before the reload worked, so reload mustn't throw (that would show as the save failing)
  test('a failed reload sets the error instead of throwing', async () => {
    vi.mocked(listDives).mockResolvedValueOnce([makeDive({ id: 'd1' })]).mockRejectedValueOnce(new Error('server down'))
    const { result } = renderHook(() => useDiveList())
    await waitFor(() => expect(result.current.dives).toHaveLength(1))

    await act(() => result.current.reload())
    expect(result.current.error).toBe('server down')
  })

  test("a trip's list asks for that trip's dives", async () => {
    vi.mocked(listDives).mockResolvedValue([])
    renderHook(() => useDiveList('t-sipadan'))
    await waitFor(() => expect(listDives).toHaveBeenCalledWith('t-sipadan'))
  })
})
