import type { ReactElement } from 'react'
import { Link } from 'react-router'

// Small print under every page, signed in or not: About (support, legal, credits), privacy, terms and support
export default function Footer(): ReactElement {
  return (
    <footer className="footer">
      <div className="footer-inner">
        <span>© {new Date().getFullYear()} REEFlection</span>
        <span className="footer-links">
          <Link to="/about">About</Link>
          <Link to="/privacy">Privacy</Link>
          <Link to="/terms">Terms</Link>
          <Link to="/support">Support</Link>
        </span>
      </div>
    </footer>
  )
}
