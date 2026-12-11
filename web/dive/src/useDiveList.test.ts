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

  // A move on trip A's page, then going to trip B before A's reload answers: B's dives stay
  test("a slow reload for the trip before does not replace the next trip's dives", async () => {
    let finishReload: (dives: ReturnType<typeof makeDive>[]) => void = () => {}
    vi.mocked(listDives)
      .mockResolvedValueOnce([makeDive({ id: 'a1' })])
      .mockReturnValueOnce(new Promise((resolve) => { finishReload = resolve }))
      .mockResolvedValueOnce([makeDive({ id: 'b1' })])
    const { result, rerender } = renderHook(({ tripId }) => useDiveList(tripId), { initialProps: { tripId: 't-a' } })
    await waitFor(() => expect(result.current.dives?.[0]?.id).toBe('a1'))

    let reloading: Promise<void> = Promise.resolve()
    act(() => { reloading = result.current.reload() })
    rerender({ tripId: 't-b' })
    await waitFor(() => expect(result.current.dives?.[0]?.id).toBe('b1'))

    await act(async () => {
      finishReload([makeDive({ id: 'a2' })])
      await reloading
    })
    expect(result.current.dives?.map((dive) => dive.id)).toEqual(['b1'])
  })

  // Two reloads at once (ex. two quick changes): the newer answer stays even if the older one comes back last
  test('a slow older reload does not replace a newer one', async () => {
    let finishOlder: (dives: ReturnType<typeof makeDive>[]) => void = () => {}
    vi.mocked(listDives)
      .mockResolvedValueOnce([makeDive({ id: 'first' })])
      .mockReturnValueOnce(new Promise((resolve) => { finishOlder = resolve }))
      .mockResolvedValueOnce([makeDive({ id: 'newer' })])
    const { result } = renderHook(() => useDiveList('t-a'))
    await waitFor(() => expect(result.current.dives?.[0]?.id).toBe('first'))

    let older: Promise<void> = Promise.resolve()
    act(() => { older = result.current.reload() })
    await act(() => result.current.reload())
    await act(async () => {
      finishOlder([makeDive({ id: 'older' })])
      await older
    })
    expect(result.current.dives?.map((dive) => dive.id)).toEqual(['newer'])
  })

  // A slow move on trip A's page finishes after going to trip B: B's checked dives stay checked
  test("a reload from the trip before does nothing on the next trip's list", async () => {
    vi.mocked(listDives).mockResolvedValueOnce([makeDive({ id: 'a1' })]).mockResolvedValueOnce([makeDive({ id: 'b1' })])
    const { result, rerender } = renderHook(({ tripId }) => useDiveList(tripId), { initialProps: { tripId: 't-a' } })
    await waitFor(() => expect(result.current.dives?.[0]?.id).toBe('a1'))
    const reloadA = result.current.reload

    rerender({ tripId: 't-b' })
    await waitFor(() => expect(result.current.dives?.[0]?.id).toBe('b1'))
    act(() => result.current.toggleOne('b1'))

    await act(() => reloadA())
    expect(result.current.selected).toEqual(new Set(['b1']))
    expect(listDives).toHaveBeenCalledTimes(2)
  })

  test("a trip's list asks for that trip's dives", async () => {
    vi.mocked(listDives).mockResolvedValue([])
    renderHook(() => useDiveList('t-sipadan'))
    await waitFor(() => expect(listDives).toHaveBeenCalledWith('t-sipadan'))
  })
})
