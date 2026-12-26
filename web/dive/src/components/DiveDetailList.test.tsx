// @vitest-environment jsdom
import { render, screen } from '@testing-library/react'
import { describe, expect, test } from 'vitest'
import { makeDive } from '../test/fixtures'
import DiveDetailList, { detailRows } from './DiveDetailList'

describe('DiveDetailList', () => {

  test('shows only the details the dive has, in words', () => {
    render(<DiveDetailList details={makeDive({
      id: 'd1', weather: 'partly_cloudy', boat: 'Spectre', suit: 'dry_suit', hood: true, gloves: true, vest: true, visibility: 'high',
      visibility_m: 24.4, gas: 'nitrox', oxygen_percent: 32, start_pressure_bar: 227.5, end_pressure_bar: 69, dive_types: ['wreck', 'night', 'blue_water', 'search_recovery'],
    })} />)
    expect(screen.getByText('Wreck, blue water, night, search & recovery')).toBeInTheDocument()
    expect(screen.getByText('Partly cloudy')).toBeInTheDocument()
    expect(screen.getByText('Dry suit')).toBeInTheDocument()
    expect(screen.getByText('Hood, gloves, vest')).toBeInTheDocument()
    expect(screen.getByText('High, about 24.4 m')).toBeInTheDocument()
    expect(screen.getByText('Nitrox, 32% oxygen')).toBeInTheDocument()
    expect(screen.getByText('228 → 69 bar')).toBeInTheDocument()
    expect(screen.queryByText('Dive computer')).not.toBeInTheDocument()
  })

  test('none: says so', () => {
    render(<DiveDetailList details={makeDive({ id: 'd1' })} />)
    expect(screen.getByText('No details yet.')).toBeInTheDocument()
  })

  test.each([
    [{ end_pressure_bar: 50 }, ['Cylinder pressure', '50 bar at the end']],
    [{ cylinder_material: 'aluminium' as const, cylinder_size: 80, cylinder_size_unit: 'cuft' as const }, ['Cylinder', 'Aluminium, 80 cu ft']],
    [{ weight_kg: 17.2, weighting: 'too_heavy' as const }, ['Weight', '17.2 kg, too heavy']],
    [{ gas: 'trimix' as const, oxygen_percent: 21, helium_percent: 35 }, ['Gas', 'Trimix 21/35']],
    [{ gas: 'trimix' as const, oxygen_percent: 21 }, ['Gas', 'Trimix, 21% oxygen']],
  ])('%o', (details, row) => {
    expect(detailRows(makeDive({ id: 'd1', ...details }))).toEqual([row])
  })
})
