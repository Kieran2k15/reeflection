// @vitest-environment jsdom
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, test, vi } from 'vitest'
import TagButtons from './TagButtons'

const OPTIONS = [{ value: 'reef', label: 'Reef' }, { value: 'wreck', label: 'Wreck' }, { value: 'night', label: 'Night' }]

describe('TagButtons', () => {

  test('picked ones show pressed', () => {
    render(<TagButtons label="Dive type" options={OPTIONS} values={['night']} onChange={vi.fn()} />)
    expect(screen.getByRole('button', { name: 'Night' })).toHaveAttribute('aria-pressed', 'true')
    expect(screen.getByRole('button', { name: 'Reef' })).toHaveAttribute('aria-pressed', 'false')
  })

  test("pressing one adds it, in the options' order", async () => {
    const onChange = vi.fn()
    render(<TagButtons label="Dive type" options={OPTIONS} values={['night']} onChange={onChange} />)
    await userEvent.setup().click(screen.getByRole('button', { name: 'Wreck' }))
    expect(onChange).toHaveBeenCalledWith(['wreck', 'night'])
  })

  test('pressing a picked one removes it', async () => {
    const onChange = vi.fn()
    render(<TagButtons label="Dive type" options={OPTIONS} values={['wreck', 'night']} onChange={onChange} />)
    await userEvent.setup().click(screen.getByRole('button', { name: 'Wreck' }))
    expect(onChange).toHaveBeenCalledWith(['night'])
  })
})
