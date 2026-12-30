import { uploadPhoto, type PhotoPlace, type UploadedPhoto } from '../api'

// Photos sent at once. The server takes a few at a time and turns more away (503) until one finishes, so two keeps it
// busy without being turned away
export const PHOTOS_AT_ONCE = 2

// One file's upload: the photo it became (or already was), or why it couldn't be added
export type PhotoUploadResult = { file: File, uploaded: UploadedPhoto, error?: undefined } | { file: File, error: string, uploaded?: undefined }

// Uploads photos to a dive or trip (or with no place, to neither), PHOTOS_AT_ONCE at a time. onEach hears about each one as it finishes, for progress.
// One failing doesn't stop the rest
export async function uploadPhotos(files: File[], place: PhotoPlace | undefined, onEach: (result: PhotoUploadResult) => void = () => {}): Promise<PhotoUploadResult[]> {

  const results: PhotoUploadResult[] = []
  let next = 0

  // Each takes the next file until there are none left
  async function sender(): Promise<void> {
    while (next < files.length) {
      const file = files[next++]

      let result: PhotoUploadResult
      try {
        result = { file, uploaded: await uploadPhoto(file, place) }
      } catch (err) {
        result = { file, error: err instanceof Error ? err.message : String(err) }
      }

      results.push(result)
      onEach(result)
    }
  }

  await Promise.all(Array.from({ length: Math.min(PHOTOS_AT_ONCE, files.length) }, sender))
  return results
}
