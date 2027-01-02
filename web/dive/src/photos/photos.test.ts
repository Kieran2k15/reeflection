import { afterEach, beforeEach, describe, expect, test, vi } from 'vitest'
import { getPhotoFile, getPhotos, photoURL, uploadPhoto, type Photo } from '../api'
import { uploadPhotos, PHOTOS_AT_ONCE } from './photoUploads'

// A response as fetch gives it. redirected: fetch followed a redirect to get it
function respond(status: number, body: unknown, { headers = {}, redirected = false }: { headers?: Record<string, string>, redirected?: boolean } = {}): Response {
  const res = new Response(JSON.stringify(body), { status, headers })
  Object.defineProperty(res, 'redirected', { value: redirected })
  return res
}

const PHOTO: Photo = { id: 'p1', dive_id: 'd1', trip_id: null, taken_at: '2026-12-16T19:01:12', width: 2048, height: 1365 }
const file = (name = 'IMG_1.jpg') => new File(['jpeg'], name, { type: 'image/jpeg' })

let fetchMock: ReturnType<typeof vi.fn>

beforeEach(() => {
  fetchMock = vi.fn()
  vi.stubGlobal('fetch', fetchMock)
})

afterEach(() => {
  vi.unstubAllGlobals()
  vi.useRealTimers()
})

describe('photo API', () => {

  test("a dive's photos, or a trip's, by its ID", async () => {
    fetchMock.mockResolvedValue(respond(200, [PHOTO]))
    expect(await getPhotos({ diveId: 'd 1' })).toEqual([PHOTO])
    expect(fetchMock).toHaveBeenCalledWith('/dive/pictures?dive_id=d%201', expect.objectContaining({ credentials: 'include' }))

    fetchMock.mockResolvedValue(respond(200, [PHOTO]))
    await getPhotos({ tripId: 't1' })
    expect(fetchMock).toHaveBeenLastCalledWith('/dive/pictures?trip_id=t1', expect.anything())
  })

  test('every photo, with no dive or trip', async () => {
    fetchMock.mockResolvedValue(respond(200, [PHOTO]))
    expect(await getPhotos()).toEqual([PHOTO])
    expect(fetchMock).toHaveBeenCalledWith('/dive/pictures', expect.anything())
  })

  test("a photo's files, for <img src>", () => {
    expect(photoURL('p1', 'thumb')).toBe('/dive/pictures/p1/thumb')
    expect(photoURL('p1', 'sd')).toBe('/dive/pictures/p1/sd')
    expect(photoURL('p1', 'hd')).toBe('/dive/pictures/p1/hd')
  })

  test('downloads the HD copy', async () => {
    fetchMock.mockResolvedValue(new Response('jpeg bytes'))
    expect(await (await getPhotoFile('p1')).text()).toBe('jpeg bytes')
    expect(fetchMock).toHaveBeenCalledWith('/dive/pictures/p1/hd', expect.anything())
  })

  test('uploads the photo with its dive, and gives the new ID', async () => {
    fetchMock.mockResolvedValueOnce(respond(201, { id: 'p9' }))

    expect(await uploadPhoto(file(), { diveId: 'd1' })).toEqual({ id: 'p9', diveId: 'd1', tripId: null, duplicate: false })

    const [path, init] = fetchMock.mock.calls[0]
    expect(path).toBe('/dive/pictures')
    expect(init.method).toBe('POST')
    expect(init.body.get('metadata')).toBe('{"dive_id":"d1"}')
    expect(init.body.get('photo').name).toBe('IMG_1.jpg')
  })

  // Uploaded to a trip, it's the trip's own photo, not from a dive
  test('uploads a photo to a trip', async () => {
    fetchMock.mockResolvedValueOnce(respond(201, { id: 'p9' }))
    expect(await uploadPhoto(file(), { tripId: 't1' })).toEqual({ id: 'p9', diveId: null, tripId: 't1', duplicate: false })
    expect(fetchMock.mock.calls[0][1].body.get('metadata')).toBe('{"trip_id":"t1"}')
  })

  // From the Photos page: on no dive or trip
  test('uploads a photo to neither', async () => {
    fetchMock.mockResolvedValueOnce(respond(201, { id: 'p9' }))
    expect(await uploadPhoto(file())).toEqual({ id: 'p9', diveId: null, tripId: null, duplicate: false })
    expect(fetchMock.mock.calls[0][1].body.get('metadata')).toBe('{}')
  })

  // The server redirects to the photo already there, and fetch follows it: that photo, wherever it is
  test('a photo already uploaded is a duplicate, staying where it is', async () => {
    fetchMock.mockResolvedValueOnce(respond(200, { ...PHOTO, dive_id: 'd-other' }, { redirected: true }))
    expect(await uploadPhoto(file(), { diveId: 'd1' })).toEqual({ id: 'p1', diveId: 'd-other', tripId: null, duplicate: true })
  })

  test('a busy server (503) is tried again after the wait it asks for', async () => {
    vi.useFakeTimers()
    fetchMock
      .mockResolvedValueOnce(respond(503, { error: 'busy' }, { headers: { 'Retry-After': '3' } }))
      .mockResolvedValueOnce(respond(201, { id: 'p9' }))

    const uploading = uploadPhoto(file(), { diveId: 'd1' })
    await vi.advanceTimersByTimeAsync(2900)
    expect(fetchMock).toHaveBeenCalledTimes(1) // still waiting

    await vi.advanceTimersByTimeAsync(200)
    expect(await uploading).toEqual({ id: 'p9', diveId: 'd1', tripId: null, duplicate: false })
    expect(fetchMock).toHaveBeenCalledTimes(2)
  })

  test("gives up on a server that stays busy, and passes on the API's error", async () => {
    vi.useFakeTimers()
    fetchMock.mockImplementation(async () => respond(503, { error: 'too many photos being uploaded right now' }, { headers: { 'Retry-After': '1' } }))

    const uploading = expect(uploadPhoto(file(), { diveId: 'd1' })).rejects.toThrow('too many photos being uploaded right now')
    await vi.advanceTimersByTimeAsync(20_000)
    await uploading
    expect(fetchMock).toHaveBeenCalledTimes(10)

    fetchMock.mockReset().mockResolvedValueOnce(respond(415, { error: "HEIC photos can't be read: send it as a JPEG" }))
    await expect(uploadPhoto(file('IMG_2.HEIC'), { diveId: 'd1' })).rejects.toThrow("HEIC photos can't be read")
  })
})

describe('uploadPhotos', () => {

  test(`sends ${PHOTOS_AT_ONCE} at a time, and one failing doesn't stop the rest`, async () => {
    let sending = 0
    let most = 0
    fetchMock.mockImplementation(async (_path: string, init: RequestInit) => {
      sending++
      most = Math.max(most, sending)
      await new Promise((resolve) => setTimeout(resolve, 5))
      sending--
      const name = ((init.body as FormData).get('photo') as File).name
      return name === 'bad.jpg' ? respond(400, { error: 'send a JPEG, PNG or WebP photo' }) : respond(201, { id: `id-${name}` })
    })

    const heard: string[] = []
    const files = ['a.jpg', 'bad.jpg', 'c.jpg', 'd.jpg', 'e.jpg'].map(file)
    const results = await uploadPhotos(files, { diveId: 'd1' }, (r) => heard.push(r.file.name))

    expect(most).toBe(PHOTOS_AT_ONCE)
    expect(heard).toHaveLength(5)
    expect(results.filter((r) => r.uploaded)).toHaveLength(4)
    expect(results.find((r) => r.file.name === 'bad.jpg')?.error).toBe('send a JPEG, PNG or WebP photo')
  })

  test("a failure that isn't an Error, ex. no connection in some browsers", async () => {
    fetchMock.mockRejectedValue('offline')
    expect(await uploadPhotos([file()], { tripId: 't1' })).toEqual([{ file: expect.any(File), error: 'offline' }])
  })

  test('nothing to send', async () => {
    expect(await uploadPhotos([], { diveId: 'd1' })).toEqual([])
    expect(fetchMock).not.toHaveBeenCalled()
  })
})
