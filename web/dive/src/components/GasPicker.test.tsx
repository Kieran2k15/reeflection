// @vitest-environment jsdom
import { render, screen } from '@testing-library/react'
import { useState } from 'react'
import userEvent from '@testing-library/user-event'
import { describe, expect, test, vi } from 'vitest'
import GasPicker, { pickedPreset } from './GasPicker'

const NONE = { gas: '', oxygen_percent: '', helium_percent: '' }

describe('GasPicker', () => {

  test('a usual mix sets the gas and its oxygen', async () => {
    const onChange = vi.fn()
    render(<GasPicker fields={NONE} onChange={onChange} />)
    await userEvent.setup().click(screen.getByRole('button', { name: 'EAN32' }))
    expect(onChange).toHaveBeenCalledWith({ gas: 'nitrox', oxygen_percent: '32', helium_percent: '' })
  })

  test('trimix asks for oxygen and helium, and shows the nitrogen left', () => {
    render(<GasPicker fields={{ gas: 'trimix', oxygen_percent: '21', helium_percent: '35' }} onChange={vi.fn()} />)
    expect(screen.getByLabelText('Oxygen (%)')).toHaveValue('21')
    expect(screen.getByLabelText('Helium (%)')).toHaveValue('35')
    expect(screen.getByText('Nitrogen 44%')).toBeInTheDocument()
  })

  test('trimix with no helium yet shows no nitrogen', () => {
    render(<GasPicker fields={{ gas: 'trimix', oxygen_percent: '21', helium_percent: '' }} onChange={vi.fn()} />)
    expect(screen.queryByText(/Nitrogen/)).not.toBeInTheDocument()
  })

  // Kept by a parent, like the forms do
  test('Nitrox (other %) stays picked while its percent is typed, ex. 32.5 (through 32, EAN32)', async () => {
    function Kept() {
      const [fields, setFields] = useState(NONE)
      return <GasPicker fields={fields} onChange={(changes) => setFields((current) => ({ ...current, ...changes }))} />
    }
    render(<Kept />)
    const user = userEvent.setup()
    await user.click(screen.getByRole('button', { name: 'Nitrox (other %)' }))
    await user.type(screen.getByLabelText('Oxygen (%)'), '32.5')

    expect(screen.getByLabelText('Oxygen (%)')).toHaveValue('32.5')
    expect(screen.getByRole('button', { name: 'Nitrox (other %)' })).toHaveAttribute('aria-pressed', 'true')
    expect(screen.getByText('Nitrogen 67.5%')).toBeInTheDocument()
  })

  test('only the percent typed is sent', async () => {
    const onChange = vi.fn()
    render(<GasPicker fields={{ gas: 'trimix', oxygen_percent: '21', helium_percent: '' }} onChange={onChange} />)
    await userEvent.setup().type(screen.getByLabelText('Helium (%)'), '3')
    expect(onChange).toHaveBeenCalledWith({ helium_percent: '3' })
  })

  test('pressing the picked one clears the gas', async () => {
    const onChange = vi.fn()
    render(<GasPicker fields={{ gas: 'air', oxygen_percent: '21', helium_percent: '' }} onChange={onChange} />)
    await userEvent.setup().click(screen.getByRole('button', { name: 'Air' }))
    expect(onChange).toHaveBeenCalledWith(NONE)
  })

  test.each([
    [{ gas: 'nitrox', oxygen_percent: '36', helium_percent: '' }, 'ean36'],
    [{ gas: 'nitrox', oxygen_percent: '28', helium_percent: '' }, 'nitrox'],
    [{ gas: 'rebreather', oxygen_percent: '', helium_percent: '' }, 'rebreather'],
    [NONE, ''],
  ])('%o is the %s button', (fields, preset) => {
    expect(pickedPreset(fields)).toBe(preset)
  })
})
