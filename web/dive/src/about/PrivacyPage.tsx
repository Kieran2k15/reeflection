import type { ReactElement } from 'react'
import { SUPPORT_EMAIL } from '../shared/support'
import { useScrollToTop } from '../shared/useScrollToTop'

// /privacy: what REEFlection keeps about you and what happens to it. Public, like /about.
// Keep it true: update it, and the date, when what's collected or who it goes to changes. Before adding an ad network
// or an ad tracking pixel: list it under "Who else sees it", and the cookies it sets under "What we collect"
export default function PrivacyPage(): ReactElement {
  useScrollToTop()
  const support = <a href={`mailto:${SUPPORT_EMAIL}`}>{SUPPORT_EMAIL}</a>
  return (
    <article className="about">
      <div className="page-head">
        <h1>Privacy policy</h1>
        <p className="muted">Last updated December 30, 2026</p>
      </div>

      <section className="panel" aria-labelledby="privacy-collect">
        <h2 id="privacy-collect">What we collect</h2>
        <ul>
          <li>From Google sign-in: your name, email and Google account ID</li>
          <li>Whatever you upload: dive files, logbook photos, dives, notes, trips, photos</li>
          <li>We keep your original dive files so we can re-crunch them when the analysis gets better. Heads up: they can have GPS and buddy names in them</li>
          <li>Two cookies: a short-lived one while you sign in with Google, and one that keeps you signed in</li>
        </ul>
      </section>

      <section className="panel" aria-labelledby="privacy-use">
        <h2 id="privacy-use">What we do with it</h2>
        <ul>
          <li>Run the app: your dives, stats and reflections</li>
          <li>Suggest trips and gear based on where and how you dive</li>
          <li>We don't sell your data</li>
        </ul>
      </section>

      <section className="panel" aria-labelledby="privacy-others">
        <h2 id="privacy-others">Who else sees it</h2>
        <ul>
          <li><a href="https://aws.amazon.com/privacy/" target="_blank" rel="noreferrer">AWS</a>: hosts everything, in Oregon</li>
          <li><a href="https://www.cloudflare.com/privacypolicy/" target="_blank" rel="noreferrer">Cloudflare</a>: carries traffic to our server, and forwards support emails</li>
          <li><a href="https://www.anthropic.com/legal/privacy" target="_blank" rel="noreferrer">Anthropic</a> (Claude): reads your dives and notes to write reflections, and your logbook pages when you scan them</li>
          <li><a href="https://policies.google.com/privacy" target="_blank" rel="noreferrer">Google</a>: sign-in and maps</li>
          <li><a href="https://sentry.io/privacy/" target="_blank" rel="noreferrer">Sentry</a>: crash reports, minus your name, email and IP. Also what you send with the support form, with the name and email you put in, plus the page and browser details Sentry adds</li>
        </ul>
      </section>

      <section className="panel" aria-labelledby="privacy-delete">
        <h2 id="privacy-delete">Deleting your stuff</h2>
        <ul>
          <li>Delete dives, trips and photos whenever you want</li>
          <li>Want your whole account gone? Email {support} from your sign-in address</li>
        </ul>
      </section>

      <section className="panel" aria-labelledby="privacy-other">
        <h2 id="privacy-other">The rest</h2>
        <ul>
          <li>18+ only</li>
          <li>If this changes, so does the date up top</li>
          <li>Questions? {support}</li>
        </ul>
      </section>
    </article>
  )
}
