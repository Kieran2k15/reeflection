// Claude reads at about 2000 px, so phone photos are shrunk first
const MAX_EDGE_PX = 2000
const JPEG_QUALITY = 0.85

// A JPEG at most MAX_EDGE_PX on its long side, turned upright from its EXIF
export async function shrinkPhoto(file: Blob): Promise<Blob> {

  let bitmap: ImageBitmap
  try {
    bitmap = await createImageBitmap(file)
  } catch {
    throw new Error("Couldn't open this photo. Try a JPEG or PNG")
  }

  const scale = Math.min(1, MAX_EDGE_PX / Math.max(bitmap.width, bitmap.height))
  const canvas = document.createElement('canvas')
  canvas.width = Math.round(bitmap.width * scale)
  canvas.height = Math.round(bitmap.height * scale)

  // No 2D drawing (rare): stop rather than send a blank page
  const context = canvas.getContext('2d')
  if (!context) {
    bitmap.close()
    throw new Error("Couldn't shrink this photo")
  }
  context.drawImage(bitmap, 0, 0, canvas.width, canvas.height)
  bitmap.close()

  return new Promise((resolve, reject) => {
    canvas.toBlob((blob) => (blob ? resolve(blob) : reject(new Error("Couldn't shrink this photo"))), 'image/jpeg', JPEG_QUALITY)
  })
}
