// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, test, vi } from 'vitest'
import { shrinkPhoto } from './photo'

// jsdom can't decode images or draw, so the browser's parts are stand-ins: a bitmap of the given size, and a canvas
// that records what it was asked for
let bitmap: { width: number, height: number, close: ReturnType<typeof vi.fn> }
let drawImage: ReturnType<typeof vi.fn>
let canvasSize: { width: number, height: number } | undefined
let jpeg: Blob | null

beforeEach(() => {
  bitmap = { width: 4000, height: 3000, close: vi.fn() }
  drawImage = vi.fn()
  jpeg = new Blob(['jpeg'], { type: 'image/jpeg' })
  canvasSize = undefined
  vi.stubGlobal('createImageBitmap', vi.fn(async () => bitmap))
  vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockImplementation(function (this: HTMLCanvasElement) {
    canvasSize = { width: this.width, height: this.height }
    return { drawImage } as unknown as CanvasRenderingContext2D
  } as unknown as HTMLCanvasElement['getContext'])
  vi.spyOn(HTMLCanvasElement.prototype, 'toBlob').mockImplementation((callback, type, quality) => {
    expect([type, quality]).toEqual(['image/jpeg', 0.85])
    callback(jpeg)
  })
})

afterEach(() => {
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

const photo = new Blob(['photo'], { type: 'image/jpeg' })

describe('shrinkPhoto', () => {

  test('a big photo is shrunk to 2000 px on its long side, keeping its shape', async () => {
    expect(await shrinkPhoto(photo)).toBe(jpeg)
    expect(canvasSize).toEqual({ width: 2000, height: 1500 })
    expect(drawImage).toHaveBeenCalledWith(bitmap, 0, 0, 2000, 1500)
    expect(bitmap.close).toHaveBeenCalled()
  })

  test('a tall photo is measured by its height', async () => {
    bitmap = { width: 3000, height: 6000, close: vi.fn() }
    await shrinkPhoto(photo)
    expect(canvasSize).toEqual({ width: 1000, height: 2000 })
  })

  test('a small photo stays its size', async () => {
    bitmap = { width: 800, height: 600, close: vi.fn() }
    await shrinkPhoto(photo)
    expect(canvasSize).toEqual({ width: 800, height: 600 })
  })

  test("a file the browser can't open", async () => {
    vi.stubGlobal('createImageBitmap', vi.fn(async () => { throw new DOMException('bad') }))
    await expect(shrinkPhoto(photo)).rejects.toThrow("Couldn't open this photo. Try a JPEG or PNG")
  })

  test('no 2D drawing', async () => {
    vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockReturnValue(null)
    await expect(shrinkPhoto(photo)).rejects.toThrow("Couldn't shrink this photo")
    expect(bitmap.close).toHaveBeenCalled()
  })

  test('no JPEG made', async () => {
    jpeg = null
    await expect(shrinkPhoto(photo)).rejects.toThrow("Couldn't shrink this photo")
  })
})
