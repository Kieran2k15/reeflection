// @vitest-environment jsdom
import { render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { describe, expect, test } from 'vitest'
import { makeTrip } from '../test/fixtures'
import TripCard from './TripCard'

function renderCard(photos: number) {
  render(<MemoryRouter><TripCard trip={makeTrip({ id: 't1', name: 'Raja Ampat', dive_count: 21, photo_count: photos })} /></MemoryRouter>)
}

describe('TripCard', () => {

  test('a camera with how many photos, like a dive in the Dives list', () => {
    renderCard(12)
    expect(screen.getByText('21 dives', { exact: false })).toBeInTheDocument()
    expect(screen.getByRole('img', { name: '12 photos' })).toBeInTheDocument()
    expect(screen.getByText('12')).toBeInTheDocument()
  })

  test('one photo', () => {
    renderCard(1)
    expect(screen.getByRole('img', { name: '1 photo' })).toBeInTheDocument()
  })

  test('no camera without photos', () => {
    renderCard(0)
    expect(screen.queryByRole('img', { name: /photo/ })).toBeNull()
  })
})
