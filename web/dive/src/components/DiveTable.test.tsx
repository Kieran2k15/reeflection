// @vitest-environment jsdom
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter, Route, Routes, useLocation } from 'react-router'
import { describe, expect, test, vi } from 'vitest'
import type { Dive } from '../api'
import { makeDive } from '../test/fixtures'
import DiveTable from './DiveTable'

function renderTable(dives: Dive[]) {
  render(
    <MemoryRouter>
      <DiveTable dives={dives} selected={new Set()} readOnly={false} onToggleOne={vi.fn()} onToggleAll={vi.fn()} onSaveName={vi.fn()} />
    </MemoryRouter>,
  )
}

describe('DiveTable', () => {

  // A pin next to the location when the dive has a position: the dive computer's, or one the diver set
  test('shows a pin for dives with a position', () => {
    renderTable([
      makeDive({ id: 'd1', start_latitude: 20.42, start_longitude: -86.92 }),
      makeDive({ id: 'd2', position: { latitude: 8.65, longitude: 97.64 } }),
      makeDive({ id: 'd3' }),
    ])
    expect(screen.getAllByRole('img', { name: 'Has a position' })).toHaveLength(2)
  })

  // A dive logged with only a date: no made-up time
  test('a dive with no time shows a dash for it', () => {
    renderTable([makeDive({ id: 'd1', dive_date: '2019-10-27', dive_time: null })])
    expect(screen.getByRole('cell', { name: '—' })).toBeInTheDocument()
  })

  // Each dive says where it came from, in the icons column after Location
  test('shows where each dive came from', () => {
    renderTable([
      makeDive({ id: 'd1', format: 'fit' }),
      makeDive({ id: 'd2', format: 'manual' }),
      makeDive({ id: 'd3', format: 'logbook' }),
    ])
    expect(screen.getByRole('img', { name: 'Garmin FIT' })).toBeInTheDocument()
    expect(screen.getByRole('img', { name: 'Entered manually' })).toBeInTheDocument()
    expect(screen.getByRole('img', { name: 'Scanned logbook' })).toBeInTheDocument()
    expect(screen.getByRole('columnheader', { name: 'Source, position and notes' })).toBeInTheDocument()
  })

  // Opened from a trip's page, the dive's page knows to link back to the trip
  test("a dive's link says which page it was opened from", async () => {
    function OpenedFrom() {
      return <p>from {(useLocation().state as { from: string }).from}</p>
    }
    render(
      <MemoryRouter initialEntries={['/trips/t1']}>
        <Routes>
          <Route path="/trips/:id" element={
            <DiveTable dives={[makeDive({ id: 'd1', location: 'Cozumel' })]} selected={new Set()} readOnly={false}
              onToggleOne={vi.fn()} onToggleAll={vi.fn()} onSaveName={vi.fn()} />
          } />
          <Route path="/dives/:id" element={<OpenedFrom />} />
        </Routes>
      </MemoryRouter>,
    )
    await userEvent.setup().click(screen.getByRole('link', { name: 'Cozumel' }))
    expect(screen.getByText('from /trips/t1')).toBeInTheDocument()
  })
})
