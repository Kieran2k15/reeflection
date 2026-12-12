// @vitest-environment jsdom
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, test, vi } from 'vitest'
import { getDive, setDivePosition, type Dive, type LatLng } from '../api'
import { makeDive } from '../test/fixtures'
import DivePositionEditor from './DivePositionEditor'

vi.mock('../api', () => ({ getDive: vi.fn(), setDivePosition: vi.fn() }))

// The Google map, as a button that picks a point, and the picked point as text
vi.mock('./PositionPickerMap', () => ({
  default: ({ picked, onPick }: { picked: LatLng | null, onPick: (position: LatLng) => void }) => (
    <>
      <button onClick={() => onPick({ lat: 8.65331, lng: 97.64519 })}>Pick on the map</button>
      <span data-testid="picked">{picked ? `${picked.lat}, ${picked.lng}` : 'none'}</span>
    </>
  ),
}))

const NO_GPS = makeDive({ id: 'd1', start_time_local: '2026-12-11T13:00:00' })

beforeEach(() => {
  vi.mocked(setDivePosition).mockReset().mockResolvedValue(undefined)
  vi.mocked(getDive).mockReset().mockImplementation(async () => ({ ...NO_GPS, position: { latitude: 8.6533, longitude: 97.6452 } }))
})

function renderEditor(dive: Dive, nearby: Dive | null = null) {
  const onChange = vi.fn()
  render(<DivePositionEditor dive={dive} mapsKey="key" nearby={nearby} onChange={onChange} />)
  return { onChange, user: userEvent.setup() }
}

describe('DivePositionEditor', () => {

  test('typed coordinates are saved, then the dive is read again', async () => {
    const { onChange, user } = renderEditor(NO_GPS)
    expect(screen.getByText(/didn't record a position/)).toBeInTheDocument()

    await user.type(screen.getByRole('textbox', { name: 'Latitude, longitude' }), '8.6533, 97.6452{Enter}')
    expect(setDivePosition).toHaveBeenCalledWith('d1', { lat: 8.6533, lng: 97.6452 })
    expect(onChange).toHaveBeenCalledWith(expect.objectContaining({ position: { latitude: 8.6533, longitude: 97.6452 } }))
  })

  test('clicking the map fills in the coordinates, to save', async () => {
    const { user } = renderEditor(NO_GPS)
    await user.click(screen.getByRole('button', { name: 'Pick on the map' }))
    expect(screen.getByRole('textbox', { name: 'Latitude, longitude' })).toHaveValue('8.6533, 97.6452')
    expect(setDivePosition).not.toHaveBeenCalled()

    await user.click(screen.getByRole('button', { name: 'Save position' }))
    expect(setDivePosition).toHaveBeenCalledWith('d1', { lat: 8.6533, lng: 97.6452 })
  })

  test("coordinates that can't be read aren't sent", async () => {
    const { user } = renderEditor(NO_GPS)
    await user.type(screen.getByRole('textbox', { name: 'Latitude, longitude' }), 'somewhere near Similan')
    await user.click(screen.getByRole('button', { name: 'Save position' }))
    expect(screen.getByText(/Enter a latitude and longitude/)).toBeInTheDocument()
    expect(setDivePosition).not.toHaveBeenCalled()
  })

  // ex. the dive before, on the same boat
  test("a nearby dive's spot is one click", async () => {
    const before = makeDive({ id: 'd0', start_time_local: '2026-12-11T10:00:00', start_latitude: 8.66, start_longitude: 97.65 })
    const { user } = renderEditor(NO_GPS, before)
    await user.click(screen.getByRole('button', { name: /^Same spot as/ }))
    expect(setDivePosition).toHaveBeenCalledWith('d1', { lat: 8.66, lng: 97.65 })
  })

  test("no Same spot button when the dive is already at that spot", () => {
    const before = makeDive({ id: 'd0', start_time_local: '2026-12-11T10:00:00', start_latitude: 8.66, start_longitude: 97.65 })
    renderEditor(makeDive({ id: 'd1', position: { latitude: 8.66, longitude: 97.65 } }), before)
    expect(screen.queryByRole('button', { name: /^Same spot as/ })).not.toBeInTheDocument()
  })

  // The file's GPS was kept: removing the diver's position goes back to it
  test("set by the diver, on a dive with GPS: goes back to the computer's position", async () => {
    const dive = makeDive({ id: 'd1', start_latitude: 8.7, start_longitude: 97.7, position: { latitude: 8.6533, longitude: 97.6452 } })
    const { user } = renderEditor(dive)
    expect(screen.getByText(/Set by you/)).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: "Use the dive computer's position" }))
    expect(setDivePosition).toHaveBeenCalledWith('d1', null)
  })

  test('set by the diver, on a dive without GPS: can be removed', async () => {
    const dive = makeDive({ id: 'd1', position: { latitude: 8.6533, longitude: 97.6452 } })
    const { user } = renderEditor(dive)
    await user.click(screen.getByRole('button', { name: 'Remove position' }))
    expect(setDivePosition).toHaveBeenCalledWith('d1', null)
  })

  // Only the computer's red pin, not a grey "Set by you" one on top of it
  test("the computer's position alone isn't shown as picked", async () => {
    const { user } = renderEditor(makeDive({ id: 'd1', start_latitude: 8.7, start_longitude: 97.7 }))
    expect(screen.getByTestId('picked')).toHaveTextContent('none')

    await user.click(screen.getByRole('button', { name: 'Pick on the map' }))
    expect(screen.getByTestId('picked')).toHaveTextContent('8.6533, 97.6452')
  })

  test("the dive's own position can't be saved again", () => {
    renderEditor(makeDive({ id: 'd1', position: { latitude: 8.6533, longitude: 97.6452 } }))
    expect(screen.getByRole('button', { name: 'Save position' })).toBeDisabled()
  })

  test('says when saving fails', async () => {
    vi.mocked(setDivePosition).mockRejectedValue(new Error('server down'))
    const { onChange, user } = renderEditor(NO_GPS)
    await user.type(screen.getByRole('textbox', { name: 'Latitude, longitude' }), '8.6533, 97.6452{Enter}')
    expect(await screen.findByText("Couldn't save the position: server down")).toBeInTheDocument()
    expect(onChange).not.toHaveBeenCalled()
  })

  // The position is saved, so don't suggest it failed
  test('saved, but reading the dive again failed: says to reload', async () => {
    vi.mocked(getDive).mockRejectedValue(new Error('server down'))
    const { user } = renderEditor(NO_GPS)
    await user.type(screen.getByRole('textbox', { name: 'Latitude, longitude' }), '8.6533, 97.6452{Enter}')
    expect(await screen.findByText(/Saved, but couldn't load the dive again: server down/)).toBeInTheDocument()
  })
})
