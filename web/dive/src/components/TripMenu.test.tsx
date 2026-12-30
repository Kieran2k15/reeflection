// @vitest-environment jsdom
import { render, screen, fireEvent } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, test, vi } from 'vitest'
import { makeTrip } from '../test/fixtures'
import TripMenu from './TripMenu'

const TRIPS = [
  makeTrip({ id: 't-sipadan', name: 'Sipadan, Malaysia', first_dive: '2026-05-09', last_dive: '2026-05-11', dive_count: 3 }),
  makeTrip({ id: 't-redsea', name: 'Red Sea, Egypt', dive_count: 2 }),
  makeTrip({ id: 't-cozumel', name: 'Cozumel, Mexico', dive_count: 1 }),
]

// Renders the menu with spies for its callbacks. currentId: the dive's trip
function renderMenu(currentId: string | null = 't-sipadan', busy = false) {
  const onPick = vi.fn()
  const onCreate = vi.fn()
  const onClose = vi.fn()
  render(<TripMenu trips={TRIPS} currentId={currentId} canRemove={currentId !== null} busy={busy} error="" onPick={onPick} onCreate={onCreate} onClose={onClose} />)
  return { onPick, onCreate, onClose, user: userEvent.setup() }
}

describe('TripMenu', () => {

  test('lists every trip with its dive count, ticking the current one', () => {
    renderMenu()
    expect(screen.getAllByRole('option').map((option) => option.textContent)).toEqual([
      expect.stringContaining('Sipadan, Malaysia'),
      expect.stringContaining('Red Sea, Egypt'),
      expect.stringContaining('Cozumel, Mexico'),
      'Remove from trip',
    ])
    expect(screen.getByRole('option', { name: /Sipadan/ })).toHaveAttribute('aria-selected', 'true')
    expect(screen.getByRole('option', { name: /Red Sea/ })).toHaveTextContent('2 dives')
  })

  // Focus stays in the search box, so the list scrolls to the highlighted row itself
  test('the arrow keys scroll the highlighted trip into view', async () => {
    const scrolled: string[] = []
    Element.prototype.scrollIntoView = function scrollIntoView(this: Element): void { scrolled.push(this.textContent ?? '') }
    const { user } = renderMenu()
    await user.keyboard('{ArrowDown}{ArrowDown}')
    expect(scrolled.at(-1)).toContain('Cozumel, Mexico')
  })

  // "Remove from trip" sits under the list, so the list claims it for screen readers
  test('the list owns Remove from trip', () => {
    renderMenu()
    const remove = screen.getByRole('option', { name: 'Remove from trip' })
    expect(screen.getByRole('listbox')).toHaveAttribute('aria-owns', remove.id)
  })

  test('focuses the search box when it opens', () => {
    renderMenu()
    expect(screen.getByRole('combobox')).toHaveFocus()
  })

  test('typing filters the trips and offers to create a new one', async () => {
    const { user } = renderMenu()
    await user.type(screen.getByRole('combobox'), 'sea')
    expect(screen.getAllByRole('option').map((option) => option.textContent)).toEqual([
      expect.stringContaining('Red Sea, Egypt'),
      '+ Create “sea”',
    ])
  })

  // Ex. two separate trips to the Channel Islands. Enter still picks the existing one, since it comes first
  test('a name that is already a trip can still be created again', async () => {
    const { user, onCreate, onPick } = renderMenu()
    await user.type(screen.getByRole('combobox'), 'red sea, EGYPT')
    expect(screen.getAllByRole('option').map((option) => option.textContent)).toEqual([
      expect.stringContaining('Red Sea, Egypt'),
      '+ Create another “red sea, EGYPT”',
    ])

    await user.keyboard('{Enter}')
    expect(onPick).toHaveBeenCalledWith('t-redsea')

    await user.click(screen.getByText(/Create another/))
    expect(onCreate).toHaveBeenCalledWith('red sea, EGYPT')
  })

  test('arrow keys and Enter pick a trip', async () => {
    const { user, onPick } = renderMenu()
    await user.keyboard('{ArrowDown}{Enter}')
    expect(onPick).toHaveBeenCalledWith('t-redsea')
  })

  test('the arrow keys stop at the ends of the list', async () => {
    const { user, onPick } = renderMenu()
    await user.keyboard('{ArrowUp}{ArrowUp}{Enter}')
    expect(onPick).toHaveBeenCalledWith('t-sipadan')
  })

  test('clicking a trip picks it', async () => {
    const { user, onPick } = renderMenu()
    await user.click(screen.getByText('Cozumel, Mexico'))
    expect(onPick).toHaveBeenCalledWith('t-cozumel')
  })

  test('Enter on a new name creates the trip', async () => {
    const { user, onCreate, onPick } = renderMenu()
    await user.type(screen.getByRole('combobox'), '  Bonaire  {Enter}')
    expect(onCreate).toHaveBeenCalledWith('Bonaire')
    expect(onPick).not.toHaveBeenCalled()
  })

  test('Remove from trip picks no trip', async () => {
    const { user, onPick } = renderMenu()
    await user.click(screen.getByText('Remove from trip'))
    expect(onPick).toHaveBeenCalledWith('')
  })

  test('no Remove from trip when the dive is in no trip', () => {
    renderMenu(null)
    expect(screen.queryByText('Remove from trip')).not.toBeInTheDocument()
  })

  test('Escape closes it', async () => {
    const { user, onClose } = renderMenu()
    await user.keyboard('{Escape}')
    expect(onClose).toHaveBeenCalledWith(true)
  })

  test('a click outside closes it, a click inside does not', () => {
    const { onClose } = renderMenu()
    fireEvent.mouseDown(screen.getByRole('combobox'))
    expect(onClose).not.toHaveBeenCalled()
    fireEvent.mouseDown(document.body)
    expect(onClose).toHaveBeenCalledWith(false)
  })

  test('picks nothing while busy saving', async () => {
    const { user, onPick } = renderMenu('t-sipadan', true)
    await user.keyboard('{ArrowDown}{Enter}')
    expect(onPick).not.toHaveBeenCalled()
  })

  // In a dialog (the photo viewer), an Escape left to the browser would close the dialog too
  test('Escape closes just the menu', () => {
    const { onClose } = renderMenu()
    expect(fireEvent.keyDown(screen.getByRole('combobox'), { key: 'Escape' })).toBe(false) // handled here
    expect(onClose).toHaveBeenCalledWith(true)
  })
})
