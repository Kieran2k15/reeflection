import googleG from '../assets/google-g.svg'
import './GoogleSignInButton.css'

export default function GoogleSignInButton({ href }: { href: string }) {
  return (
    <a className="gsi-material-button" href={href}>
      {/* Hover/press highlight layer */}
      <div className="gsi-material-button-state"></div>
      <div className="gsi-material-button-content-wrapper">
        <div className="gsi-material-button-icon">
          <img src={googleG} alt="" />
        </div>
        <span className="gsi-material-button-contents">Sign in with Google</span>
      </div>
    </a>
  )
}
