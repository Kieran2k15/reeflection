// @vitest-environment jsdom
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, test, vi } from 'vitest'
import { CHOICES } from '../diveChoices'
import ChoiceButtons from './ChoiceButtons'

describe('ChoiceButtons', () => {

  test('picks one, and pressing the picked one again clears it', async () => {
    const onChange = vi.fn()
    const { rerender } = render(<ChoiceButtons label="Weather" options={CHOICES.weather} value="" onChange={onChange} />)
    expect(screen.getByRole('group', { name: 'Weather' })).toBeInTheDocument()

    const user = userEvent.setup()
    await user.click(screen.getByRole('button', { name: 'Partly cloudy' }))
    expect(onChange).toHaveBeenLastCalledWith('partly_cloudy')

    rerender(<ChoiceButtons label="Weather" options={CHOICES.weather} value="partly_cloudy" onChange={onChange} />)
    expect(screen.getByRole('button', { name: 'Partly cloudy' })).toHaveAttribute('aria-pressed', 'true')
    await user.click(screen.getByRole('button', { name: 'Partly cloudy' }))
    expect(onChange).toHaveBeenLastCalledWith('')
  })
})
