// @vitest-environment jsdom
import { act, renderHook, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, test, vi } from 'vitest'
import { getDive, listDives, type Dive } from '../api'
import { makeDive } from '../test/fixtures'
import { useDiveList } from './useDiveList'

vi.mock('../api', () => ({ getDive: vi.fn(), listDives: vi.fn(), updateDive: vi.fn() }))

beforeEach(() => {
  vi.mocked(listDives).mockReset()
  vi.mocked(getDive).mockReset()
})

describe('useDiveList', () => {

  // Clearing a location the user typed brings back the one from the dive's position or file, which only the API knows
  test('a cleared location shows what the API has after saving', async () => {
    vi.mocked(listDives).mockResolvedValueOnce([makeDive({ id: 'd1', location: 'Cozumel' })])
    vi.mocked(getDive).mockResolvedValueOnce(makeDive({ id: 'd1', location: 'Phang Nga, Thailand' }))
    const { result } = renderHook(() => useDiveList())
    await waitFor(() => expect(result.current.dives).toHaveLength(1))

    await act(() => result.current.saveName(result.current.dives![0], { location: '' }))
    await waitFor(() => expect(result.current.dives?.[0].location).toBe('Phang Nga, Thailand'))
  })

  // Two quick edits: the first save's read-back comes back last, and doesn't undo the second
  test("a slow read-back from an earlier save doesn't undo a later one", async () => {
    vi.mocked(listDives).mockResolvedValueOnce([makeDive({ id: 'd1', location: null })])
    let answerFirst: (dive: Dive) => void = () => {}
    vi.mocked(getDive)
      .mockImplementationOnce(() => new Promise((resolve) => { answerFirst = resolve }))
      .mockResolvedValueOnce(makeDive({ id: 'd1', location: 'Bonaire' }))
    const { result } = renderHook(() => useDiveList())
    await waitFor(() => expect(result.current.dives).toHaveLength(1))

    await act(() => result.current.saveName(result.current.dives![0], { location: 'Cozumel' }))
    await act(() => result.current.saveName(result.current.dives![0], { location: 'Bonaire' }))
    await act(async () => answerFirst(makeDive({ id: 'd1', location: 'Cozumel' })))
    expect(result.current.dives?.[0].location).toBe('Bonaire')
  })

  // The save worked, so a failed read back keeps the location as typed
  test('a failed read back after saving keeps the typed location', async () => {
    vi.mocked(listDives).mockResolvedValueOnce([makeDive({ id: 'd1', location: null })])
    vi.mocked(getDive).mockRejectedValueOnce(new Error('server down'))
    const { result } = renderHook(() => useDiveList())
    await waitFor(() => expect(result.current.dives).toHaveLength(1))

    await act(() => result.current.saveName(result.current.dives![0], { location: ' Bonaire ' }))
    expect(result.current.dives?.[0].location).toBe('Bonaire')
    expect(result.current.error).toBe('')
  })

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

  test('a failed first load sets the error', async () => {
    vi.mocked(listDives).mockRejectedValueOnce(new Error('server down'))
    const { result } = renderHook(() => useDiveList())
    await waitFor(() => expect(result.current.error).toBe('server down'))
    expect(result.current.dives).toBeNull()
  })

  test('a checkbox checks a dive, and again unchecks it', async () => {
    vi.mocked(listDives).mockResolvedValueOnce([makeDive({ id: 'd1' }), makeDive({ id: 'd2' })])
    const { result } = renderHook(() => useDiveList())
    await waitFor(() => expect(result.current.dives).toHaveLength(2))

    act(() => result.current.toggleOne('d1'))
    act(() => result.current.toggleOne('d2'))
    act(() => result.current.toggleOne('d1'))
    expect(result.current.selected).toEqual(new Set(['d2']))
  })

  test('select all checks every dive, or unchecks them all when they all are', async () => {
    vi.mocked(listDives).mockResolvedValueOnce([makeDive({ id: 'd1' }), makeDive({ id: 'd2' })])
    const { result } = renderHook(() => useDiveList())
    await waitFor(() => expect(result.current.dives).toHaveLength(2))

    act(() => result.current.toggleOne('d1'))
    act(() => result.current.toggleAll())
    expect(result.current.selected).toEqual(new Set(['d1', 'd2']))

    act(() => result.current.toggleAll())
    expect(result.current.selected.size).toBe(0)
  })

  test('select all does nothing while loading', () => {
    vi.mocked(listDives).mockReturnValue(new Promise(() => {}))
    const { result } = renderHook(() => useDiveList())
    act(() => result.current.toggleAll())
    expect(result.current.selected.size).toBe(0)
  })

  test("a trip's list asks for that trip's dives", async () => {
    vi.mocked(listDives).mockResolvedValue([])
    renderHook(() => useDiveList('t-sipadan'))
    await waitFor(() => expect(listDives).toHaveBeenCalledWith('t-sipadan'))
  })
})
