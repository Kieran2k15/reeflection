import type { ReactElement } from 'react'
import { Link } from 'react-router'
import { SUPPORT_EMAIL } from './support'

// Small print under every page, signed in or not: About (support, legal, credits), privacy, terms and support.
// The links are at the bottom of the page, and the app doesn't reset scroll, so they go to the top themselves
export default function Footer(): ReactElement {
  return (
    <footer className="footer">
      <div className="footer-inner">
        <span>© {new Date().getFullYear()} REEFlection</span>
        <span className="footer-links">
          <Link to="/about" onClick={toTop}>About</Link>
          <Link to="/privacy" onClick={toTop}>Privacy</Link>
          <Link to="/terms" onClick={toTop}>Terms</Link>
          <a href={`mailto:${SUPPORT_EMAIL}`}>Support</a>
        </span>
      </div>
    </footer>
  )
}

function toTop() {
  window.scrollTo(0, 0)
}
