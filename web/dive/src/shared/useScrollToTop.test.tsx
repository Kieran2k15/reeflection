// @vitest-environment jsdom
import { render } from '@testing-library/react'
import { describe, expect, test, vi } from 'vitest'
import { useScrollToTop } from './useScrollToTop'

function Page() {
  useScrollToTop()
  return null
}

describe('useScrollToTop', () => {

  test('scrolls to the top once, when the page opens', () => {
    const scrollTo = vi.spyOn(window, 'scrollTo').mockImplementation(() => {})
    const { rerender } = render(<Page />)
    rerender(<Page />)
    expect(scrollTo).toHaveBeenCalledTimes(1)
    expect(scrollTo).toHaveBeenCalledWith(0, 0)
    scrollTo.mockRestore()
  })
})
