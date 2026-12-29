// @vitest-environment jsdom
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { createMemoryRouter, RouterProvider, useLocation } from 'react-router'
import { afterEach, beforeEach, describe, expect, test, vi } from 'vitest'
import { makeDive } from '../test/fixtures'
import DivePage from './DivePage'

// A dive entered by hand: no chart, no reflection to load
const DIVE = makeDive({ id: 'd1', format: 'manual', location: 'Cape Kri', trip_id: 't1' })

// The API, as far as this page asks it: the dive, the list for older and newer, and nothing else
beforeEach(() => {
  vi.stubGlobal('fetch', vi.fn(async (url: string) => {
    const path = String(url)
    const body = path.endsWith('/dive/dives/d1') ? DIVE : path.endsWith('/dive/dives') ? [DIVE] : []
    return new Response(JSON.stringify(body), { status: 200 })
  }))
})

afterEach(() => vi.unstubAllGlobals())

// The address showing, to check the tab is in it
function Address() {
  const location = useLocation()
  return <p data-testid="address">{location.pathname + location.search}</p>
}

describe('Dive page', () => {

  // Opened from a trip, the back link goes to the trip, on every tab: changing tabs used to drop where it was opened from
  test('"Back to trip" stays when changing tabs', async () => {
    // A data router, as in the app: the Details tab asks before leaving with changes not saved
    const router = createMemoryRouter(
      [{ path: '/dives/:id', element: <><DivePage mapsKey="" readOnly={false} /><Address /></> }],
      { initialEntries: [{ pathname: '/dives/d1', state: { from: '/trips/t1' } }] },
    )
    render(<RouterProvider router={router} />)
    const user = userEvent.setup()
    expect(await screen.findByRole('link', { name: '← Back to trip' })).toHaveAttribute('href', '/trips/t1')

    for (const tab of ['Photos', 'Details', 'Settings', 'Overview']) {
      await user.click(screen.getByRole('button', { name: tab }))
      expect(screen.getByRole('link', { name: '← Back to trip' })).toHaveAttribute('href', '/trips/t1')
    }
    expect(screen.getByTestId('address')).toHaveTextContent(/^\/dives\/d1$/)
  })
})
