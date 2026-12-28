// @vitest-environment jsdom
import { act, renderHook, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, test, vi } from 'vitest'
import { getDivePhotos, type Photo } from './api'
import { useDivePhotos } from './useDivePhotos'

vi.mock('./api', () => ({ getDivePhotos: vi.fn() }))

const photo = (id: string): Photo => ({ id, dive_id: 'd1', trip_id: null, taken_at: null, width: null, height: null })

beforeEach(() => {
  vi.mocked(getDivePhotos).mockReset()
})

describe('useDivePhotos', () => {

  test('loads, reads again keeping the photos showing meanwhile, and removes one', async () => {
    vi.mocked(getDivePhotos).mockResolvedValueOnce([photo('p1')])
    const { result } = renderHook(() => useDivePhotos('d1'))
    await waitFor(() => expect(result.current.photos).toEqual([photo('p1')]))

    let answer: (list: Photo[]) => void = () => {}
    vi.mocked(getDivePhotos).mockReturnValueOnce(new Promise((resolve) => { answer = resolve }))
    act(() => result.current.reload())
    expect(result.current.photos).toEqual([photo('p1')]) // not blanked while reading again

    await act(async () => answer([photo('p1'), photo('p2')]))
    expect(result.current.photos).toHaveLength(2)

    act(() => result.current.remove('p1'))
    expect(result.current.photos).toEqual([photo('p2')])
  })

  test("another dive: the previous dive's photos go while its own load", async () => {
    vi.mocked(getDivePhotos).mockResolvedValueOnce([photo('p1')])
    const { result, rerender } = renderHook(({ id }) => useDivePhotos(id), { initialProps: { id: 'd1' } })
    await waitFor(() => expect(result.current.photos).toEqual([photo('p1')]))

    let answer: (list: Photo[]) => void = () => {}
    vi.mocked(getDivePhotos).mockReturnValueOnce(new Promise((resolve) => { answer = resolve }))
    rerender({ id: 'd2' })
    expect(result.current.photos).toBeNull()

    await act(async () => answer([photo('p2')]))
    expect(result.current.photos).toEqual([photo('p2')])
  })

  test("a slow answer for a dive already left is ignored", async () => {
    let lateAnswer: (list: Photo[]) => void = () => {}
    vi.mocked(getDivePhotos)
      .mockReturnValueOnce(new Promise((resolve) => { lateAnswer = resolve }))
      .mockResolvedValueOnce([photo('p2')])

    const { result, rerender } = renderHook(({ id }) => useDivePhotos(id), { initialProps: { id: 'd1' } })
    rerender({ id: 'd2' })
    await waitFor(() => expect(result.current.photos).toEqual([photo('p2')]))

    await act(async () => lateAnswer([photo('p1')]))
    expect(result.current.photos).toEqual([photo('p2')])
  })

  test('says why when they fail to load', async () => {
    vi.mocked(getDivePhotos).mockRejectedValueOnce(new Error('server down'))
    const { result } = renderHook(() => useDivePhotos('d1'))
    await waitFor(() => expect(result.current.error).toBe('server down'))
    expect(result.current.photos).toBeNull()
  })
})
