// @vitest-environment jsdom
import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { createMemoryRouter, RouterProvider } from 'react-router'
import { beforeEach, describe, expect, test, vi } from 'vitest'
import { createDive, scanLogbook, type ScannedDive } from '../api'
import { shrinkPhoto } from './photo'
import ScanLogbook from './ScanLogbook'

vi.mock('../api', () => ({ createDive: vi.fn(), scanLogbook: vi.fn() }))
vi.mock('./photo', () => ({ shrinkPhoto: vi.fn() }))
vi.mock('../dive-site/PositionPickerMap', () => ({ default: () => null }))

// A dive as read from a page: only what a test sets, the rest unread
function scanned(fields: Partial<ScannedDive>): ScannedDive {
  return { date: null, time_in: null, max_depth_m: null, dive_time_minutes: null, min_temp_c: null, water_type: null, site_name: null, notes: null, latitude: null, longitude: null, ...fields }
}

const KOH_BON = scanned({ date: '2026-12-11', time_in: '11:49', max_depth_m: 24.7, dive_time_minutes: 56, site_name: 'Koh Bon' })
const RICHELIEU = scanned({ date: '2026-12-11', time_in: '14:30', max_depth_m: 18, dive_time_minutes: 50, site_name: 'Richelieu Rock' })

beforeEach(() => {
  vi.mocked(shrinkPhoto).mockReset().mockResolvedValue(new Blob(['small']))
  vi.mocked(scanLogbook).mockReset()
  vi.mocked(createDive).mockReset().mockResolvedValueOnce('d1').mockResolvedValueOnce('d2')
  // jsdom has no object URLs
  URL.createObjectURL = vi.fn(() => 'blob:page')
  URL.revokeObjectURL = vi.fn()
})

function renderScan() {
  // A data router, as in the app: the tab asks before leaving with dives not saved
  const router = createMemoryRouter([
    { path: '/add', element: <ScanLogbook mapsKey="key" /> },
  ], { initialEntries: ['/add?tab=scan'] })
  render(<RouterProvider router={router} />)
  return userEvent.setup()
}

// Choosing a photo: the hidden input the button opens
async function choosePhoto(user: ReturnType<typeof userEvent.setup>): Promise<void> {
  const input = document.querySelector<HTMLInputElement>('input[type=file]')!
  await user.upload(input, new File(['jpeg'], 'page.jpg', { type: 'image/jpeg' }))
}

describe('ScanLogbook', () => {

  test('one dive on the page: checked in the form, saved with its photo, then listed as saved', async () => {
    vi.mocked(scanLogbook).mockResolvedValue({ logbook_scan_key: 'uploads/u1/logbook/p.jpg', dives: [KOH_BON], saved_dive_ids: [null] })
    const user = renderScan()
    await choosePhoto(user)

    expect(await screen.findByLabelText('Max depth (m)')).toHaveValue('24.7')
    expect(screen.getByLabelText('Site name')).toHaveValue('Koh Bon')

    // The page shows small beside the form, to check against
    expect(screen.getByRole('img', { name: 'The logbook page read (opens full size)' })).toHaveAttribute('src', 'blob:page')

    await user.click(screen.getByRole('button', { name: 'Save' }))
    expect(createDive).toHaveBeenCalledWith(expect.objectContaining({
      max_depth_m: 24.7, site_name: 'Koh Bon', logbook_scan_key: 'uploads/u1/logbook/p.jpg', logbook_scan_index: 0,
    }))

    // Back on the list, marked saved, with a link to it (in this tab: there's nothing else in the list)
    expect(await screen.findByRole('link', { name: 'Open' })).toHaveAttribute('href', '/dives/d1')
    expect(screen.queryByText('New')).not.toBeInTheDocument()
  })

  test("two dives: pick one, save it, it's marked saved, then the other, staying on the list", async () => {
    vi.mocked(scanLogbook).mockResolvedValue({ logbook_scan_key: 'uploads/u1/logbook/p.jpg', dives: [KOH_BON, RICHELIEU], saved_dive_ids: [null, null] })
    const user = renderScan()
    await choosePhoto(user)

    await user.click(await screen.findByRole('button', { name: 'Edit details of Dive 2 · 2026-12-11 · Richelieu Rock' }))
    expect(screen.getByLabelText('Max depth (m)')).toHaveValue('18')
    await user.click(screen.getByRole('button', { name: 'Save' }))
    expect(createDive).toHaveBeenLastCalledWith(expect.objectContaining({ logbook_scan_index: 1 }))

    // Back on the page's dives: the second saved, with a link to it, the first still to check and save
    const open = await screen.findByRole('link', { name: 'Open Dive 2 · 2026-12-11 · Richelieu Rock in a new tab' })
    expect(open).toHaveAttribute('href', '/dives/d1')
    expect(open).toHaveAttribute('target', '_blank')
    expect(screen.queryByRole('button', { name: /Richelieu Rock/ })).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Edit details of Dive 1 · 2026-12-11 · Koh Bon' })).toBeInTheDocument()
    expect(screen.getAllByText('New')).toHaveLength(1)
    await user.click(screen.getByRole('button', { name: 'Edit details of Dive 1 · 2026-12-11 · Koh Bon' }))
    await user.click(screen.getByRole('button', { name: 'Save' }))

    // Both saved: still on the list, both with links
    expect(createDive).toHaveBeenLastCalledWith(expect.objectContaining({ logbook_scan_index: 0 }))
    expect(await screen.findByRole('link', { name: 'Open Dive 1 · 2026-12-11 · Koh Bon in a new tab' })).toHaveAttribute('href', '/dives/d2')
    expect(screen.queryByRole('button', { name: /^Edit details of/ })).not.toBeInTheDocument()
  })

  test('a page scanned again shows the dives already saved from it', async () => {
    vi.mocked(scanLogbook).mockResolvedValue({ logbook_scan_key: 'uploads/u1/logbook/p.jpg', dives: [KOH_BON, RICHELIEU], saved_dive_ids: ['d9', null] })
    const user = renderScan()
    await choosePhoto(user)

    expect(await screen.findByRole('link', { name: 'Open Dive 1 · 2026-12-11 · Koh Bon in a new tab' })).toHaveAttribute('href', '/dives/d9')
    expect(screen.queryByRole('button', { name: /Koh Bon/ })).not.toBeInTheDocument()

    // Saving the other one: both saved, still on the list
    await user.click(screen.getByRole('button', { name: 'Edit details of Dive 2 · 2026-12-11 · Richelieu Rock' }))
    await user.click(screen.getByRole('button', { name: 'Save' }))
    expect(await screen.findByRole('link', { name: 'Open Dive 2 · 2026-12-11 · Richelieu Rock in a new tab' })).toHaveAttribute('href', '/dives/d1')
  })

  test('the check form has Summary and Details tabs, the details read from the page are on Details and saved', async () => {
    vi.mocked(scanLogbook).mockResolvedValue({ logbook_scan_key: 'uploads/u1/logbook/p.jpg', dives: [{ ...KOH_BON, boat: 'Spectre', entry: 'boat', visibility_m: 24.4, suit: 'dry_suit' }], saved_dive_ids: [null] })
    const user = renderScan()
    await choosePhoto(user)

    // On Summary at first: the details are there, just not showing
    expect(await screen.findByRole('button', { name: 'Overview' })).toHaveAttribute('aria-pressed', 'true')
    expect(screen.getByLabelText('Boat')).not.toBeVisible()

    await user.click(screen.getByRole('button', { name: 'Details' }))
    expect(screen.getByLabelText('Boat')).toHaveValue('Spectre')
    expect(screen.getByLabelText('Visibility estimate (m)')).toHaveValue('24.4')
    expect(screen.getByRole('button', { name: 'Dry suit' })).toHaveAttribute('aria-pressed', 'true')
    expect(within(screen.getByRole('group', { name: 'Entry' })).getByRole('button', { name: 'Boat' })).toHaveAttribute('aria-pressed', 'true')
    expect(screen.getByLabelText('Max depth (m)')).not.toBeVisible()

    await user.click(screen.getByRole('button', { name: 'Save' }))
    expect(createDive).toHaveBeenCalledWith(expect.objectContaining({ boat: 'Spectre', entry: 'boat', visibility_m: 24.4, suit: 'dry_suit' }))
  })

  test("one dive on the page, already saved: listed as saved, not opened to save again", async () => {
    vi.mocked(scanLogbook).mockResolvedValue({ logbook_scan_key: 'uploads/u1/logbook/p.jpg', dives: [KOH_BON], saved_dive_ids: ['d9'] })
    const user = renderScan()
    await choosePhoto(user)
    // Nothing else on the page to come back for: opens in this tab
    const open = await screen.findByRole('link', { name: 'Open' })
    expect(open).toHaveAttribute('href', '/dives/d9')
    expect(open).not.toHaveAttribute('target')
    expect(screen.queryByLabelText('Max depth (m)')).not.toBeInTheDocument()
  })

  test('pages scanned one after another build up one list, and a page scanned again is listed once', async () => {
    const pageOne = { logbook_scan_key: 'uploads/u1/logbook/one.jpg', dives: [KOH_BON, RICHELIEU], saved_dive_ids: [null, null] }
    const pageTwo = { logbook_scan_key: 'uploads/u1/logbook/two.jpg', dives: [KOH_BON, RICHELIEU], saved_dive_ids: [null, null] }
    vi.mocked(scanLogbook).mockResolvedValueOnce(pageOne).mockResolvedValueOnce(pageTwo).mockResolvedValueOnce(pageOne)
    const user = renderScan()

    await choosePhoto(user)
    await screen.findByRole('button', { name: 'Edit details of Dive 2 · 2026-12-11 · Richelieu Rock' })
    await choosePhoto(user)
    expect(await screen.findByRole('button', { name: 'Edit details of Dive 4 · 2026-12-11 · Richelieu Rock' })).toBeInTheDocument()

    await choosePhoto(user)
    await vi.waitFor(() => expect(scanLogbook).toHaveBeenCalledTimes(3))
    expect(screen.getAllByRole('button', { name: /^Edit details of/ })).toHaveLength(4)
  })

  test('several photos at once: read one after another into one list, and ones that fail or are empty are named', async () => {
    vi.mocked(scanLogbook)
      .mockResolvedValueOnce({ logbook_scan_key: 'uploads/u1/logbook/one.jpg', dives: [KOH_BON], saved_dive_ids: [null] })
      .mockRejectedValueOnce(new Error('could not read the page, try again'))
      .mockResolvedValueOnce({ logbook_scan_key: 'uploads/u1/logbook/three.jpg', dives: [RICHELIEU], saved_dive_ids: [null] })
      .mockResolvedValueOnce({ logbook_scan_key: 'uploads/u1/logbook/four.jpg', dives: [], saved_dive_ids: [] })
    const user = renderScan()

    const input = document.querySelector<HTMLInputElement>('input[type=file]')!
    await user.upload(input, ['one', 'two', 'three', 'four'].map((name) => new File(['jpeg'], `${name}.jpg`, { type: 'image/jpeg' })))

    // A dive from each page that was read, listed (not opened, with more than one photo)
    expect(await screen.findByRole('button', { name: 'Edit details of Dive 2 · 2026-12-11 · Richelieu Rock' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Edit details of Dive 1 · 2026-12-11 · Koh Bon' })).toBeInTheDocument()
    expect(screen.getByRole('alert')).toHaveTextContent("Couldn't read two.jpg: could not read the page, try again")
    expect(await screen.findByText('No dives found on four.jpg.')).toBeInTheDocument()
    expect(scanLogbook).toHaveBeenCalledTimes(4)
  })

  test('a one-dive page scanned when there is already a list: added to the list, not opened', async () => {
    vi.mocked(scanLogbook)
      .mockResolvedValueOnce({ logbook_scan_key: 'uploads/u1/logbook/one.jpg', dives: [KOH_BON, RICHELIEU], saved_dive_ids: [null, null] })
      .mockResolvedValueOnce({ logbook_scan_key: 'uploads/u1/logbook/two.jpg', dives: [KOH_BON], saved_dive_ids: [null] })
    const user = renderScan()

    await choosePhoto(user)
    await screen.findByRole('button', { name: 'Edit details of Dive 2 · 2026-12-11 · Richelieu Rock' })
    await choosePhoto(user)

    expect(await screen.findByRole('button', { name: 'Edit details of Dive 3 · 2026-12-11 · Koh Bon' })).toBeInTheDocument()
    expect(screen.queryByLabelText('Max depth (m)')).not.toBeInTheDocument()
  })

  test('closing the tab with dives not saved asks first', async () => {
    vi.mocked(scanLogbook).mockResolvedValue({ logbook_scan_key: 'uploads/u1/logbook/p.jpg', dives: [KOH_BON, RICHELIEU], saved_dive_ids: [null, 'd9'] })
    const user = renderScan()
    await choosePhoto(user)
    await screen.findByRole('button', { name: /^Edit details of/ })

    const closing = new Event('beforeunload', { cancelable: true })
    window.dispatchEvent(closing)
    expect(closing.defaultPrevented).toBe(true)
  })

  test('a page with no dives says so, and another can be scanned', async () => {
    vi.mocked(scanLogbook).mockResolvedValue({ logbook_scan_key: 'uploads/u1/logbook/p.jpg', dives: [], saved_dive_ids: [] })
    const user = renderScan()
    await choosePhoto(user)
    expect(await screen.findByText('No dives found on this page.')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Scan more pages' })).toBeEnabled()
  })

  test("a photo that can't be opened or read says why", async () => {
    vi.mocked(shrinkPhoto).mockRejectedValue(new Error("Couldn't open this photo. Try a JPEG or PNG"))
    const user = renderScan()
    await choosePhoto(user)
    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't read this page: Couldn't open this photo. Try a JPEG or PNG")
    expect(scanLogbook).not.toHaveBeenCalled()

    vi.mocked(shrinkPhoto).mockResolvedValue(new Blob(['small']))
    vi.mocked(scanLogbook).mockRejectedValue(new Error('could not read the page, try again'))
    await choosePhoto(user)
    expect(await screen.findByRole('alert')).toHaveTextContent('could not read the page, try again')
  })

  test('corrections are kept going back to the list: there when opened again, and saved by Save', async () => {
    vi.mocked(scanLogbook).mockResolvedValue({ logbook_scan_key: 'uploads/u1/logbook/p.jpg', dives: [KOH_BON, RICHELIEU], saved_dive_ids: [null, null] })
    const user = renderScan()
    await choosePhoto(user)

    await user.click(await screen.findByRole('button', { name: 'Edit details of Dive 2 · 2026-12-11 · Richelieu Rock' }))
    await user.clear(screen.getByLabelText('Site name'))
    await user.type(screen.getByLabelText('Site name'), 'Koh Tachai')
    await user.click(screen.getByRole('button', { name: '← Scanned dives' }))

    // Listed by its corrected name, and opened with the correction
    await user.click(screen.getByRole('button', { name: 'Edit details of Dive 2 · 2026-12-11 · Koh Tachai' }))
    expect(screen.getByLabelText('Site name')).toHaveValue('Koh Tachai')
    expect(screen.getByLabelText('Max depth (m)')).toHaveValue('18')
    await user.click(screen.getByRole('button', { name: '← Scanned dives' }))

    await user.click(screen.getByRole('button', { name: 'Save Dive 2 · 2026-12-11 · Koh Tachai' }))
    expect(createDive).toHaveBeenCalledWith(expect.objectContaining({ site_name: 'Koh Tachai', logbook_scan_index: 1 }))
  })

  test('Save on one dive saves it as read, without the form; one missing its date has only Edit details', async () => {
    const NO_DATE = scanned({ time_in: '09:00', max_depth_m: 12, dive_time_minutes: 40, site_name: 'Shark Point' })
    vi.mocked(scanLogbook).mockResolvedValue({ logbook_scan_key: 'uploads/u1/logbook/p.jpg', dives: [KOH_BON, RICHELIEU, NO_DATE], saved_dive_ids: [null, null, null] })
    const user = renderScan()
    await choosePhoto(user)

    await user.click(await screen.findByRole('button', { name: 'Save Dive 2 · 2026-12-11 · Richelieu Rock' }))
    expect(createDive).toHaveBeenCalledTimes(1)
    expect(createDive).toHaveBeenCalledWith(expect.objectContaining({ site_name: 'Richelieu Rock', logbook_scan_key: 'uploads/u1/logbook/p.jpg', logbook_scan_index: 1 }))

    // Still on the list, marked saved; the others are still to do
    expect(await screen.findByText(/Saved/)).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Save Dive 1 · 2026-12-11 · Koh Bon' })).toBeEnabled()
    expect(screen.getByRole('button', { name: 'Edit details of Dive 3 · Shark Point' })).toBeEnabled()
    expect(screen.queryByRole('button', { name: 'Save Dive 3 · Shark Point' })).not.toBeInTheDocument()
  })

  test('Add all saves every dive not saved yet, as read, and lists them saved', async () => {
    vi.mocked(scanLogbook).mockResolvedValue({ logbook_scan_key: 'uploads/u1/logbook/p.jpg', dives: [KOH_BON, RICHELIEU], saved_dive_ids: [null, null] })
    const user = renderScan()
    await choosePhoto(user)

    await user.click(await screen.findByRole('button', { name: 'Add all 2' }))
    expect(createDive).toHaveBeenNthCalledWith(1, expect.objectContaining({ site_name: 'Koh Bon', logbook_scan_key: 'uploads/u1/logbook/p.jpg', logbook_scan_index: 0 }))
    expect(createDive).toHaveBeenNthCalledWith(2, expect.objectContaining({ site_name: 'Richelieu Rock', logbook_scan_index: 1 }))
    expect(await screen.findAllByText(/Saved/)).toHaveLength(2)
    expect(screen.queryByRole('button', { name: /Add all/ })).not.toBeInTheDocument()
  })

  test('Add all skips a dive missing what it needs, and says which, to check by hand', async () => {
    const NO_DATE = scanned({ time_in: '09:00', max_depth_m: 12, dive_time_minutes: 40, site_name: 'Shark Point' })
    const NO_TIME = scanned({ date: '2019-10-27', max_depth_m: 9.3, dive_time_minutes: 22, site_name: 'Pedro Pt' })
    vi.mocked(scanLogbook).mockResolvedValue({ logbook_scan_key: 'uploads/u1/logbook/p.jpg', dives: [KOH_BON, NO_DATE, NO_TIME], saved_dive_ids: [null, null, null] })
    const user = renderScan()
    await choosePhoto(user)

    // Before adding: only the dive with no date is marked as needing changes, and says why
    expect(await screen.findByRole('img', { name: 'Needs changes before saving: Enter the date of the dive' })).toBeInTheDocument()
    expect(screen.getAllByRole('img', { name: /Needs changes/ })).toHaveLength(1)

    await user.click(await screen.findByRole('button', { name: 'Add all 3' }))

    // The page had only a date for Pedro Pt: added, marked as no time
    expect(createDive).toHaveBeenCalledTimes(2)
    expect(createDive).toHaveBeenNthCalledWith(2, expect.objectContaining({ dive_date: '2019-10-27', dive_time: null }))
    expect(await screen.findByRole('alert')).toHaveTextContent("Dive 2 · Shark Point wasn't added: Enter the date of the dive, then save it.")
    expect(screen.getByRole('button', { name: 'Edit details of Dive 2 · Shark Point' })).toBeEnabled()
    expect(screen.getByRole('button', { name: 'Add all 1' })).toBeInTheDocument()
  })

  test('Add all: one that fails to save says why, and the rest carry on', async () => {
    vi.mocked(createDive).mockReset().mockRejectedValueOnce(new Error('server down')).mockResolvedValueOnce('d2')
    vi.mocked(scanLogbook).mockResolvedValue({ logbook_scan_key: 'uploads/u1/logbook/p.jpg', dives: [KOH_BON, RICHELIEU], saved_dive_ids: [null, null] })
    const user = renderScan()
    await choosePhoto(user)

    await user.click(await screen.findByRole('button', { name: 'Add all 2' }))
    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't add Dive 1 · 2026-12-11 · Koh Bon: server down")
    expect(createDive).toHaveBeenCalledTimes(2)
    expect(await screen.findByRole('button', { name: 'Add all 1' })).toBeInTheDocument()
  })
})
