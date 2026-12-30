import type { ReactElement } from 'react'

export default function Footer(): ReactElement {
  return (
    <footer className="footer">
      <div className="footer-inner">
        <span>© {new Date().getFullYear()} REEFlection</span>
        <span>
          Dive areas from <a href="https://www.geonames.org" target="_blank" rel="noreferrer">GeoNames</a>,{' '}
          <a href="https://creativecommons.org/licenses/by/4.0/" target="_blank" rel="noreferrer">CC BY 4.0</a>
        </span>
      </div>
    </footer>
  )
}
