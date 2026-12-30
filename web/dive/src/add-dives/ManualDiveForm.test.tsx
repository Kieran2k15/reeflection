// @vitest-environment jsdom
import { fireEvent, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter, Route, Routes } from 'react-router'
import { beforeEach, describe, expect, test, vi } from 'vitest'
import { createDive, type LatLng } from '../api'
import ManualDiveForm from './ManualDiveForm'

vi.mock('../api', () => ({ createDive: vi.fn() }))

// The Google map, as a button that picks a point
vi.mock('../dive-site/PositionPickerMap', () => ({
  default: ({ onPick }: { onPick: (position: LatLng) => void }) => (
    <button type="button" onClick={() => onPick({ lat: 8.65331, lng: 97.64519 })}>Pick on the map</button>
  ),
}))

beforeEach(() => {
  vi.mocked(createDive).mockReset().mockResolvedValue('d9')
})

function renderForm(details = false, mapsKey = 'key') {
  render(
    <MemoryRouter initialEntries={['/add?tab=manual']}>
      <Routes>
        <Route path="/add" element={<ManualDiveForm mapsKey={mapsKey} details={details} />} />
        <Route path="/dives/:id" element={<p>Dive page</p>} />
      </Routes>
    </MemoryRouter>,
  )
  return userEvent.setup()
}

describe('ManualDiveForm', () => {

  test("adds the dive, then opens its page", async () => {
    const user = renderForm()
    await user.type(screen.getByLabelText('Date'), '2026-12-11')
    await user.type(screen.getByLabelText('Time in'), '11:49')
    await user.type(screen.getByLabelText('Max depth (m)'), '24.7')
    await user.type(screen.getByLabelText('Dive time (min)'), '56')
    await user.type(screen.getByLabelText('Site name'), 'Koh Bon')
    await user.click(screen.getByRole('button', { name: 'Add dive' }))

    expect(createDive).toHaveBeenCalledWith({
      dive_date: '2026-12-11', dive_time: '11:49:00', duration_seconds: 3360, max_depth_m: 24.7, water_type: 'salt', site_name: 'Koh Bon',
    })
    expect(await screen.findByText('Dive page')).toBeInTheDocument()
  })

  // Saved from the Details tab with the date missing: back to the Summary tab, where the date is
  test('a problem with the summary shows the Summary tab', async () => {
    const user = renderForm(true)
    await user.click(screen.getByRole('button', { name: 'Details' }))
    await user.click(screen.getByRole('button', { name: 'Add dive' }))

    expect(screen.getByRole('alert')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Overview' })).toHaveAttribute('aria-pressed', 'true')
    expect(screen.getByLabelText('Date')).toBeVisible()
    expect(createDive).not.toHaveBeenCalled()
  })

  test('salt or fresh: one is always picked, salt to start with', async () => {
    const user = renderForm()
    expect(screen.getByRole('button', { name: 'Salt' })).toHaveAttribute('aria-pressed', 'true')
    await user.click(screen.getByRole('button', { name: 'Fresh' }))
    await user.click(screen.getByRole('button', { name: 'Fresh' }))
    expect(screen.getByRole('button', { name: 'Fresh' })).toHaveAttribute('aria-pressed', 'true')
  })

  // Typed in by hand: one form, no tabs and no details (the dive can be changed later)
  test('without details: no tabs', () => {
    renderForm()
    expect(screen.queryByRole('button', { name: 'Details' })).not.toBeInTheDocument()
    expect(screen.queryByLabelText('Boat')).not.toBeInTheDocument()
  })

  test('a point picked on the map, and fresh water, are sent with the dive', async () => {
    const user = renderForm()
    await user.type(screen.getByLabelText('Date'), '2026-12-11')
    await user.type(screen.getByLabelText('Time in'), '11:49')
    await user.type(screen.getByLabelText('Max depth (m)'), '24.7')
    await user.type(screen.getByLabelText('Dive time (min)'), '56')
    await user.click(screen.getByRole('button', { name: 'Pick on the map' }))
    await user.click(screen.getByRole('button', { name: 'Fresh' }))
    await user.click(screen.getByRole('button', { name: 'Add dive' }))
    expect(createDive).toHaveBeenCalledWith(expect.objectContaining({ position: { latitude: 8.6533, longitude: 97.6452 }, water_type: 'fresh' }))
  })

  test('coordinates can be typed instead, and ones that are not coordinates say so', async () => {
    const user = renderForm()
    await user.type(screen.getByLabelText('Date'), '2026-12-11')
    await user.type(screen.getByLabelText('Max depth (m)'), '24.7')
    await user.type(screen.getByLabelText('Dive time (min)'), '56')

    await user.type(screen.getByRole('textbox', { name: 'Latitude, longitude' }), 'near Similan')
    await user.click(screen.getByRole('button', { name: 'Add dive' }))
    expect(await screen.findByText('Enter coordinates like 8.6533, 97.6452')).toBeInTheDocument()
    expect(createDive).not.toHaveBeenCalled()

    await user.clear(screen.getByRole('textbox', { name: 'Latitude, longitude' }))
    await user.type(screen.getByRole('textbox', { name: 'Latitude, longitude' }), '8.6533, 97.6452')
    await user.click(screen.getByRole('button', { name: 'Add dive' }))
    expect(createDive).toHaveBeenCalledWith(expect.objectContaining({ position: { latitude: 8.6533, longitude: 97.6452 } }))
  })

  test('without a map, coordinates can still be typed and removed', async () => {
    const user = renderForm(false, '')
    expect(screen.queryByRole('button', { name: 'Pick on the map' })).not.toBeInTheDocument()

    await user.type(screen.getByRole('textbox', { name: 'Latitude, longitude' }), '8.6533, 97.6452')
    await user.click(screen.getByRole('button', { name: 'Remove pin' }))
    expect(screen.getByRole('textbox', { name: 'Latitude, longitude' })).toHaveValue('')
  })

  test('a pin can be removed again before saving', async () => {
    const user = renderForm()
    await user.type(screen.getByLabelText('Date'), '2026-12-11')
    await user.type(screen.getByLabelText('Time in'), '11:49')
    await user.type(screen.getByLabelText('Max depth (m)'), '24.7')
    await user.type(screen.getByLabelText('Dive time (min)'), '56')
    expect(screen.queryByRole('button', { name: 'Remove pin' })).not.toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'Pick on the map' }))
    await user.click(screen.getByRole('button', { name: 'Remove pin' }))
    expect(screen.queryByRole('button', { name: 'Remove pin' })).not.toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'Add dive' }))
    expect(createDive).toHaveBeenCalledWith(expect.not.objectContaining({ position: expect.anything() }))
  })

  // Two presses before the first answer comes back: one dive
  test('a double-click adds the dive once', async () => {
    vi.mocked(createDive).mockReturnValue(new Promise(() => {}))
    const user = renderForm()
    await user.type(screen.getByLabelText('Date'), '2026-12-11')
    await user.type(screen.getByLabelText('Time in'), '11:49')
    await user.type(screen.getByLabelText('Max depth (m)'), '24.7')
    await user.type(screen.getByLabelText('Dive time (min)'), '56')

    const form = screen.getByRole('button', { name: 'Add dive' }).closest('form')!
    fireEvent.submit(form)
    fireEvent.submit(form)
    expect(createDive).toHaveBeenCalledTimes(1)
  })

  test("says what's missing, and sends nothing", async () => {
    const user = renderForm()
    await user.click(screen.getByRole('button', { name: 'Add dive' }))
    expect(screen.getByRole('alert')).toHaveTextContent('Enter the date of the dive')
    expect(screen.getByLabelText('Max depth (m)')).toHaveAttribute('aria-required', 'true')
    expect(screen.getByLabelText('Site name')).not.toHaveAttribute('aria-required')
    expect(createDive).not.toHaveBeenCalled()
  })

  test("shows the API's answer when it refuses the dive, and stays on the form", async () => {
    vi.mocked(createDive).mockRejectedValue(new Error('invalid dive: max_depth_m must be more than 0 and at most 350'))
    const user = renderForm()
    await user.type(screen.getByLabelText('Date'), '2026-12-11')
    await user.type(screen.getByLabelText('Time in'), '11:49')
    await user.type(screen.getByLabelText('Max depth (m)'), '400')
    await user.type(screen.getByLabelText('Dive time (min)'), '56')
    await user.click(screen.getByRole('button', { name: 'Add dive' }))

    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't add the dive: invalid dive: max_depth_m must be more than 0 and at most 350")
    expect(screen.getByRole('button', { name: 'Add dive' })).toBeEnabled()
  })
})
