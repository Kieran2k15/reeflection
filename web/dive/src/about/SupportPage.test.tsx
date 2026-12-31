// @vitest-environment jsdom
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import * as Sentry from '@sentry/react'
import { MemoryRouter } from 'react-router'
import { beforeEach, describe, expect, test, vi } from 'vitest'
import type { User } from '../api'
import SupportPage, { MESSAGE_MAX } from './SupportPage'

vi.mock('@sentry/react', () => ({ sendFeedback: vi.fn(), getClient: vi.fn(), lastEventId: vi.fn() }))

beforeEach(() => {
  vi.mocked(Sentry.sendFeedback).mockReset().mockResolvedValue('event-1')
  vi.mocked(Sentry.getClient).mockReset().mockReturnValue({} as ReturnType<typeof Sentry.getClient>) // Sentry is on
  vi.mocked(Sentry.lastEventId).mockReset().mockReturnValue(undefined) // no error yet on this visit
})

const DIVER: User = { rktube_id: 'u1', name: 'Kieran', email: 'kieran@example.com' }

function renderPage(user?: User) {
  render(<MemoryRouter><SupportPage user={user} /></MemoryRouter>)
  return userEvent.setup()
}

const messageBox = () => screen.getByRole('textbox', { name: /Bugs, questions or ideas/ })

describe('SupportPage', () => {

  test('sends the message, with the name and email, to Sentry, then says thanks', async () => {
    const user = renderPage(DIVER)
    expect(screen.getByRole('textbox', { name: 'Name' })).toHaveValue('Kieran') // the account's, to start
    expect(screen.getByRole('textbox', { name: 'Email, for a reply' })).toHaveValue('kieran@example.com')

    await user.type(messageBox(), '  The chart is upside down  ')
    await user.click(screen.getByRole('button', { name: 'Send' }))

    expect(Sentry.sendFeedback).toHaveBeenCalledWith(expect.objectContaining({
      message: 'The chart is upside down', name: 'Kieran', email: 'kieran@example.com', source: 'support-page',
    }))
    expect(await screen.findByText("Thanks, it's sent.")).toBeInTheDocument()
    expect(screen.getByText("We'll reply to kieran@example.com.")).toBeInTheDocument()
  })

  test('signed out, or the demo: empty name and email, and no email means no reply', async () => {
    const user = renderPage({ ...DIVER, name: 'Barry Cuda', email: '', read_only: true })
    expect(screen.getByRole('textbox', { name: 'Name' })).toHaveValue('')

    await user.type(messageBox(), 'Nice app')
    await user.click(screen.getByRole('button', { name: 'Send' }))

    expect(Sentry.sendFeedback).toHaveBeenCalledWith(expect.objectContaining({ message: 'Nice app', name: undefined, email: undefined }))
    expect(await screen.findByText(/won't be able to answer/)).toBeInTheDocument()
  })

  test('the message is capped', () => {
    renderPage()
    expect(messageBox()).toHaveAttribute('maxLength', String(MESSAGE_MAX))
    expect(screen.getByRole('textbox', { name: 'Name' })).toHaveAttribute('maxLength', '200')
  })

  test('linked to the last error on this visit, if there was one', async () => {
    vi.mocked(Sentry.lastEventId).mockReturnValue('error-7')
    const user = renderPage()
    await user.type(messageBox(), 'It crashed')
    await user.click(screen.getByRole('button', { name: 'Send' }))
    expect(Sentry.sendFeedback).toHaveBeenCalledWith(expect.objectContaining({ associatedEventId: 'error-7' }))
  })

  test('nothing to send until there is a message', async () => {
    const user = renderPage()
    expect(screen.getByRole('button', { name: 'Send' })).toBeDisabled()
    await user.type(messageBox(), '   ')
    expect(screen.getByRole('button', { name: 'Send' })).toBeDisabled()
  })

  test("it can't be sent: says so, with the email instead, keeps the message, and logs why", async () => {
    vi.mocked(Sentry.sendFeedback).mockRejectedValue(new Error('ERROR_TIMEOUT'))
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => {})
    const user = renderPage()
    await user.type(messageBox(), 'Hello')
    await user.click(screen.getByRole('button', { name: 'Send' }))

    expect(await screen.findByRole('alert')).toHaveTextContent(/Couldn't send it\. Email us instead at/)
    expect(messageBox()).toHaveValue('Hello')
    expect(warn).toHaveBeenCalledWith('Support form: sending to Sentry failed', expect.any(Error))
    warn.mockRestore()
  })

  test('no Sentry in this build (the dev server): says so, and tries nothing', async () => {
    vi.mocked(Sentry.getClient).mockReturnValue(undefined)
    const user = renderPage()
    await user.type(messageBox(), 'Hello')
    await user.click(screen.getByRole('button', { name: 'Send' }))

    expect(screen.getByRole('alert')).toHaveTextContent("The support form isn't set up in this build.")
    expect(Sentry.sendFeedback).not.toHaveBeenCalled()
  })

  test('Send another starts a new message', async () => {
    const user = renderPage(DIVER)
    await user.type(messageBox(), 'One')
    await user.click(screen.getByRole('button', { name: 'Send' }))
    await user.click(await screen.findByRole('button', { name: 'Send another' }))
    expect(messageBox()).toHaveValue('')
  })
})
