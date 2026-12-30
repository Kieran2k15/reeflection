import { afterEach, beforeEach, describe, expect, test, vi } from 'vitest'
import * as api from './api'

// The photo calls are in photos.test.ts

// A JSON response as fetch gives it
function respond(status: number, body: unknown = {}, statusText = ''): Response {
  return new Response(JSON.stringify(body), { status, statusText })
}

let fetchMock: ReturnType<typeof vi.fn>

beforeEach(() => {
  fetchMock = vi.fn(async () => respond(200))
  vi.stubGlobal('fetch', fetchMock)
})

afterEach(() => {
  vi.unstubAllGlobals()
})

// The path, method and JSON body of the nth request (0 is the first)
function sent(n = 0): { path: string, method: string, body: unknown } {
  const [path, init] = fetchMock.mock.calls[n] as [string, RequestInit]
  return { path, method: init.method ?? 'GET', body: typeof init.body === 'string' ? JSON.parse(init.body) : init.body }
}

describe('requests', () => {

  test('send the sign-in cookie', async () => {
    await api.apiFetch('/dive/dives', { method: 'POST' })
    expect(fetchMock).toHaveBeenCalledWith('/dive/dives', { method: 'POST', credentials: 'include' })
  })

  test("a failure is the API's error", async () => {
    fetchMock.mockResolvedValue(respond(400, { error: 'name is required' }))
    await expect(api.createTrip('')).rejects.toThrow('name is required')
  })

  test('a failure without one is its status', async () => {
    fetchMock.mockResolvedValue(new Response('<html>Bad gateway</html>', { status: 502, statusText: 'Bad Gateway' }))
    await expect(api.getTrips()).rejects.toThrow('502 Bad Gateway')
  })
})

// Reads that answer with the API's JSON, and the request each makes
describe.each<[string, () => Promise<unknown>, string]>([
  ['getMe', () => api.getMe(), '/auth/me'],
  ['getDiveConfig', () => api.getDiveConfig(), '/dive/config'],
  ['listDives', () => api.listDives(), '/dive/dives'],
  ["listDives for a trip", () => api.listDives('t 1'), '/dive/dives?trip=t%201'],
  ['getDive', () => api.getDive('d/1'), '/dive/dives/d%2F1'],
  ['getSummary', () => api.getSummary(), '/dive/summary'],
  ['getReflection', () => api.getReflection('d1'), '/dive/dives/d1/reflection'],
  ['getLatestDive', () => api.getLatestDive(), '/dive/dives/latest'],
  ['getTrips', () => api.getTrips(), '/dive/trips'],
  ['getTrip', () => api.getTrip('t1'), '/dive/trips/t1'],
  ['getDrawings', () => api.getDrawings(), '/dive/drawings'],
])('%s', (_name, call, path) => {

  test('GETs it and gives the JSON', async () => {
    fetchMock.mockResolvedValue(respond(200, { answer: 42 }))
    expect(await call()).toEqual({ answer: 42 })
    expect(sent()).toEqual({ path, method: 'GET', body: undefined })
  })

  test('throws when the API fails', async () => {
    fetchMock.mockResolvedValue(respond(500, { error: 'database is down' }))
    await expect(call()).rejects.toThrow('database is down')
  })
})

describe('not there is null, not an error', () => {

  test.each<[string, () => Promise<unknown>, number]>([
    ['signed out', () => api.getMe(), 401],
    ['no maps key when signed out', () => api.getDiveConfig(), 401],
    ['no such dive', () => api.getDive('d1'), 404],
    ['no reflection yet', () => api.getReflection('d1'), 404],
    ['no dives yet', () => api.getLatestDive(), 404],
    ['no such trip', () => api.getTrip('t1'), 404],
    ['no logbook scan', () => api.getLogbookScan('d1'), 404],
  ])('%s', async (_name, call, status) => {
    fetchMock.mockResolvedValue(respond(status, { error: 'not found' }))
    expect(await call()).toBeNull()
  })
})

// Changes, and the request each makes
describe.each<[string, () => Promise<unknown>, string, string, unknown]>([
  ['createReflection', () => api.createReflection('d1'), 'POST', '/dive/dives/d1/reflection', undefined],
  ['deleteDive', () => api.deleteDive('d1'), 'DELETE', '/dive/dives/d1', undefined],
  ['updateDive', () => api.updateDive('d1', { site_name: 'Cape Kri' }), 'PATCH', '/dive/dives/d1', { site_name: 'Cape Kri' }],
  ['createTrip', () => api.createTrip('Raja Ampat'), 'POST', '/dive/trips', { name: 'Raja Ampat' }],
  ['renameTrip', () => api.renameTrip('t1', 'Bonaire'), 'PATCH', '/dive/trips/t1', { name: 'Bonaire' }],
  ['setTripCover', () => api.setTripCover('t1', 'reef'), 'PATCH', '/dive/trips/t1', { cover_id: 'reef' }],
  ['setTripCover back to the default', () => api.setTripCover('t1', null), 'PATCH', '/dive/trips/t1', { cover_id: '' }],
  ['deleteTrip', () => api.deleteTrip('t1'), 'DELETE', '/dive/trips/t1', undefined],
  ['deletePhoto', () => api.deletePhoto('p1'), 'DELETE', '/dive/pictures/p1', undefined],
  ['updatePhoto', () => api.updatePhoto('p1', { dive_id: 'd2' }), 'PATCH', '/dive/pictures/p1', { dive_id: 'd2' }],
  ['startDemo', () => api.startDemo(), 'POST', '/auth/demo', undefined],
  ['reprocessDives', () => api.reprocessDives(), 'POST', '/dive/dives/reprocess', undefined],
  ['reprocessDive', () => api.reprocessDive('d1'), 'POST', '/dive/dives/d1/reprocess', undefined],
  ['signOut', () => api.signOut(), 'POST', '/auth/logout', undefined],
  ['setDivePosition', () => api.setDivePosition('d1', { lat: -0.5, lng: 130.7 }), 'PATCH', '/dive/dives/d1', { position: { latitude: -0.5, longitude: 130.7 } }],
  ['setDivePosition cleared', () => api.setDivePosition('d1', null), 'PATCH', '/dive/dives/d1', { position: {} }],
])('%s', (_name, call, method, path, body) => {

  test(`${method}s it`, async () => {
    await call()
    expect(sent()).toEqual({ path, method, body })
  })

  test('throws when the API fails', async () => {
    fetchMock.mockResolvedValue(respond(403, { error: 'read-only account' }))
    await expect(call()).rejects.toThrow('read-only account')
  })
})

describe('dives', () => {

  test("createDive gives the new dive's ID", async () => {
    fetchMock.mockResolvedValue(respond(201, { id: 'd9' }))
    expect(await api.createDive({ dive_date: '2026-12-11', dive_time: null, duration_seconds: 2700, max_depth_m: 18 })).toBe('d9')
    expect(sent()).toMatchObject({ path: '/dive/dives/create', method: 'POST', body: { dive_date: '2026-12-11', max_depth_m: 18 } })
  })

  test('uploadFiles sends every file and gives what happened to each', async () => {
    const results: api.UploadResult[] = [{ filename: 'a.fit', format: 'fit', size: 4, status: 'stored', dives: 1 }]
    fetchMock.mockResolvedValue(respond(200, results))
    const files = [new File(['a'], 'a.fit'), new File(['b'], 'b.uddf')]
    expect(await api.uploadFiles(files)).toEqual(results)

    const form = sent().body as FormData
    expect(form.getAll('files').map((file) => (file as File).name)).toEqual(['a.fit', 'b.uddf'])
  })

  test('scanLogbook sends the photo and gives what was read', async () => {
    const result: api.ScanResult = { logbook_scan_key: 'k', dives: [], saved_dive_ids: [] }
    fetchMock.mockResolvedValue(respond(200, result))
    expect(await api.scanLogbook(new Blob(['jpeg']))).toEqual(result)

    expect(sent().path).toBe('/dive/dives/scan')
    expect(((sent().body as FormData).get('photo') as File).name).toBe('page.jpg')
  })

  test("getLogbookScan gives the page's photo", async () => {
    fetchMock.mockResolvedValue(new Response('jpeg bytes'))
    const photo = await api.getLogbookScan('d1')
    expect(await photo?.text()).toBe('jpeg bytes')
    expect(sent().path).toBe('/dive/dives/d1/logbook-scan')
  })
})

describe('many dives at once', () => {

  const ids = Array.from({ length: 2500 }, (_, i) => `d${i}`)

  test('batchUpdateDives sends 1000 at a time and adds up how many changed', async () => {
    fetchMock.mockImplementation(async (_path, init: RequestInit) =>
      respond(200, { updated: JSON.parse(init.body as string).ids.length }))

    expect(await api.batchUpdateDives(ids, { trip_id: 't1' })).toBe(2500)
    expect(fetchMock).toHaveBeenCalledTimes(3)
    expect(sent(0)).toEqual({ path: '/dive/dives', method: 'PATCH', body: { ids: ids.slice(0, 1000), changes: { trip_id: 't1' } } })
    expect((sent(2).body as { ids: string[] }).ids).toEqual(ids.slice(2000))
  })

  test('deleteDives sends 1000 at a time and adds up how many went', async () => {
    fetchMock.mockImplementation(async (_path, init: RequestInit) =>
      respond(200, { deleted: JSON.parse(init.body as string).ids.length - 1 })) // one already gone each time

    expect(await api.deleteDives(ids)).toBe(2497)
    expect(fetchMock).toHaveBeenCalledTimes(3)
    expect(sent(1)).toEqual({ path: '/dive/dives/delete', method: 'POST', body: { ids: ids.slice(1000, 2000) } })
  })

  test('stops at the first failure', async () => {
    fetchMock.mockResolvedValueOnce(respond(200, { deleted: 1000 })).mockResolvedValueOnce(respond(500, { error: 'timed out' }))
    await expect(api.deleteDives(ids)).rejects.toThrow('timed out')
    expect(fetchMock).toHaveBeenCalledTimes(2)
  })

  test('none to send is no request', async () => {
    expect(await api.batchUpdateDives([], { trip_id: 't1' })).toBe(0)
    expect(await api.deleteDives([])).toBe(0)
    expect(fetchMock).not.toHaveBeenCalled()
  })
})

test('signInURL starts Google sign-in, coming back to the page', () => {
  expect(api.signInURL('/dives?tab=all')).toBe('/auth/google/login?return_to=%2Fdives%3Ftab%3Dall')
})
