import type { ReactElement } from 'react'
import { Link } from 'react-router'
import { SUPPORT_EMAIL } from '../shared/support'
import { useScrollToTop } from '../shared/useScrollToTop'

// /about: how to get help, the legal side, and credits. Open to anyone, signed in or not, like /privacy: app stores
// and Google sign-in need the privacy policy to be public
export default function AboutPage(): ReactElement {
  useScrollToTop()
  return (
    <article className="about">
      <div className="page-head">
        <h1>About REEFlection</h1>
      </div>

      <section className="panel" aria-labelledby="about-support">
        <h2 id="about-support">Support</h2>
        <p>
          For bugs, questions or ideas, use the <Link to="/support">support form</Link>, or email{' '}
          <a href={`mailto:${SUPPORT_EMAIL}`}>{SUPPORT_EMAIL}</a>.
        </p>
      </section>

      <section className="panel" aria-labelledby="about-safety">
        <h2 id="about-safety">Safety</h2>
        <p>
          REEFlection isn't a dive computer. It looks back at dives you've already done, and it can get things wrong.
          The reflections are written by AI and aren't professional advice. Plan and dive by your training and your
          computer.
        </p>
      </section>

      <section className="panel" aria-labelledby="about-legal">
        <h2 id="about-legal">Privacy and terms</h2>
        <p>
          The <Link to="/privacy">privacy policy</Link> says what REEFlection keeps about you and how to delete it.
          Using REEFlection means agreeing to the <Link to="/terms">terms of use</Link>.
        </p>
      </section>

      <section className="panel" aria-labelledby="about-code">
        <h2 id="about-code">Source code</h2>
        <p>
          The code is <a href="https://github.com/Kieran2k15/reeflection" target="_blank" rel="noreferrer">on GitHub</a> if
          you want to see how it works. It's not open source, though: © 2026 REEFlection, all rights reserved.
        </p>
      </section>

      <section className="panel" aria-labelledby="about-credits">
        <h2 id="about-credits">Credits</h2>
        <ul>
          <li>
            Dive areas: <a href="https://www.geonames.org" target="_blank" rel="noreferrer">GeoNames</a>{' '}
            (<a href="https://creativecommons.org/licenses/by/4.0/" target="_blank" rel="noreferrer">CC BY 4.0</a>)
          </li>
          <li>Maps: <a href="https://cloud.google.com/maps-platform/terms" target="_blank" rel="noreferrer">Google Maps</a></li>
          <li>Icons: <a href="https://lucide.dev" target="_blank" rel="noreferrer">Lucide</a> (ISC), some from <a href="https://feathericons.com" target="_blank" rel="noreferrer">Feather</a> (MIT)</li>
          <li>
            Code: <a href="https://react.dev" target="_blank" rel="noreferrer">React</a>,{' '}
            <a href="https://reactrouter.com" target="_blank" rel="noreferrer">React Router</a>,{' '}
            <a href="https://recharts.org" target="_blank" rel="noreferrer">Recharts</a>,{' '}
            <a href="https://visgl.github.io/react-google-maps/" target="_blank" rel="noreferrer">react-google-maps</a>,{' '}
            <a href="https://github.com/getsentry/sentry-javascript" target="_blank" rel="noreferrer">Sentry's SDK</a> (MIT)
          </li>
          <li>Error reports: <a href="https://sentry.io" target="_blank" rel="noreferrer">Sentry</a></li>
          <li>Reflections and logbook reading: <a href="https://www.anthropic.com" target="_blank" rel="noreferrer">Claude</a></li>
        </ul>
      </section>
    </article>
  )
}
