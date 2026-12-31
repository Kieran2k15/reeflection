import { useState, type FormEvent, type ReactElement } from 'react'
import * as Sentry from '@sentry/react'
import type { User } from '../api'
import { SUPPORT_EMAIL } from '../shared/support'
import { useScrollToTop } from '../shared/useScrollToTop'

// The most a message, and a name or email, can be. The page is public, so anything sent from it is capped
export const MESSAGE_MAX = 5000
const FIELD_MAX = 200

// /support: a form for bugs, questions and ideas, sent to Sentry's User Feedback (with the release, and linked to the
// last error reported on this visit, if any, so a bug report comes with its context), and the support address for
// anyone who'd rather email. Public, like /about.
// Signed in, the name and email start as the account's (not the demo's: those aren't the visitor's)
export default function SupportPage({ user }: { user?: User }): ReactElement {
  useScrollToTop()

  const own = user && !user.read_only ? user : undefined
  const [message, setMessage] = useState('')
  const [name, setName] = useState(own?.name ?? '')
  const [email, setEmail] = useState(own?.email ?? '')

  const [sending, setSending] = useState(false)
  const [sent, setSent] = useState(false)
  const [error, setError] = useState('')

  async function send(event: FormEvent<HTMLFormElement>): Promise<void> {
    event.preventDefault()
    if (!message.trim() || sending) return
    setError('')

    // No Sentry in this build (the dev server has no DSN): it can't be sent, and that's not a fault to report
    if (!Sentry.getClient()) {
      setError("The support form isn't set up in this build.")
      return
    }

    setSending(true)
    try {
      await Sentry.sendFeedback({
        message: message.trim().slice(0, MESSAGE_MAX),
        name: name.trim().slice(0, FIELD_MAX) || undefined,
        email: email.trim().slice(0, FIELD_MAX) || undefined,
        source: 'support-page',
        url: window.location.href,
        associatedEventId: Sentry.lastEventId(), // the last error reported on this visit, if any
      })
      setSent(true)
    } catch (err) {
      // Sentry gives a code (ex. a timeout, or blocked by an ad blocker) that means nothing to the visitor. The console
      // keeps it, for working out why: reporting it to Sentry wouldn't help, that's what failed
      console.warn('Support form: sending to Sentry failed', err)
      setError("Couldn't send it.")
    } finally {
      setSending(false)
    }
  }

  const mail = <a href={`mailto:${SUPPORT_EMAIL}`}>{SUPPORT_EMAIL}</a>

  return (
    <article className="about">
      <div className="page-head">
        <h1>Support</h1>
      </div>

      <section className="panel">
        {sent ? (
          <div className="support-sent" role="status">
            <p><strong>Thanks, it's sent.</strong></p>
            <p className="muted">{email.trim() ? `We'll reply to ${email.trim()}.` : "There's no email to reply to, so we won't be able to answer."}</p>
            <button type="button" className="link-button" onClick={() => { setSent(false); setMessage('') }}>Send another</button>
          </div>
        ) : (
          <form className="support-form" onSubmit={send}>
            <label className="form-field">
              <span className="required">Bugs, questions or ideas</span>
              <textarea className="text-input" rows={6} maxLength={MESSAGE_MAX} value={message} onChange={(e) => setMessage(e.target.value)} required />
            </label>
            <div className="form-grid">
              <label className="form-field">
                Name
                <input className="text-input" maxLength={FIELD_MAX} value={name} onChange={(e) => setName(e.target.value)} autoComplete="name" />
              </label>
              <label className="form-field">
                Email, for a reply
                <input className="text-input" type="email" maxLength={FIELD_MAX} value={email} onChange={(e) => setEmail(e.target.value)} autoComplete="email" />
              </label>
            </div>
            {error && <p className="error" role="alert">{error} Email us instead at {mail}.</p>}
            <button type="submit" className="button" disabled={!message.trim() || sending}>
              {sending ? 'Sending...' : 'Send'}
            </button>
          </form>
        )}
      </section>

      <p className="muted">Or email {mail}.</p>
    </article>
  )
}
