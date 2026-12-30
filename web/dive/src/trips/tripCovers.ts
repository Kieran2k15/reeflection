// The sketches for trip covers (a trip's cover can also be one of its photos, TripCover.tsx).
// A water background with a scene on top, both .svg files (200x100) in assets/trip-covers.
// The user can pick the scene (a built-in Picture, its file is named by the picture's ID, Trip.cover_id).
// Otherwise it, and always the water, is picked from the trip's ID

type Scene = {
  name: string // the file name without .svg. For scenes, the built-in Picture's ID
  url: string
}

// Scenes from an import.meta.glob, in name order, so the order doesn't depend on the build
function scenesByName(files: Record<string, string>): Scene[] {
  return Object.entries(files)
    .map(([path, url]) => ({ name: path.slice(path.lastIndexOf('/') + 1, -'.svg'.length), url }))
    .sort((sceneA, sceneB) => sceneA.name.localeCompare(sceneB.name))
}

const SCENES = scenesByName(import.meta.glob<string>('../assets/trip-covers/scenes/*.svg', { eager: true, query: '?url', import: 'default' }))
const WATERS = scenesByName(import.meta.glob<string>('../assets/trip-covers/water/*.svg', { eager: true, query: '?url', import: 'default' }))

// Whether there's a drawing for this picture. Pictures without one (ex. a drawing that was removed) aren't offered
export function hasDrawing(pictureId: string | null): boolean {
  return SCENES.some((scene) => scene.name === pictureId)
}

// A number from the trip's ID, so the same trip always gets the same picture
function pick(id: string, count: number): number {
  let hash = 0
  for (const char of id) {
    hash = (hash * 31 + char.charCodeAt(0)) >>> 0
  }
  return hash % count
}

// The built-in picture a trip gets when none is picked, from the trip's ID
export function defaultPicture(id: string): string {
  return SCENES[pick(id, SCENES.length)].name
}

// The water and scene URLs for a trip. The picked scene (its picture ID), or one from the trip's ID when there's none.
// A picture without a drawing (ex. one that was removed) gets the default too
export function coverUrls(id: string, coverId: string | null): { water: string, scene: string } {

  // Picked separately, so any scene can go on any water
  const water = WATERS[pick(id + 'water', WATERS.length)].url
  const picked = SCENES.find((scene) => scene.name === coverId)
  const scene = (picked ?? SCENES[pick(id, SCENES.length)]).url

  return { water, scene }
}
