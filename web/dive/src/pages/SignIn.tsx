import { signInURL } from '../api'
import GoogleSignInButton from '../components/GoogleSignInButton'
import { Logo } from '../components/Logo'
import preview from '../assets/signin-preview.svg'
import previewDark from '../assets/signin-preview-dark.svg'

export default function SignIn() {
  return (
    <main className="signin">
      <div className="signin-text">

        <Logo height={72} />

        {/* Kicks off Google auth flow. Comes back to the page you were on */}
        <GoogleSignInButton href={signInURL(window.location.href)} />

      </div>

      {/* Launch page image */}
      <picture className="signin-art">
        <source srcSet={previewDark} media="(prefers-color-scheme: dark)" />
        <img src={preview} alt="" />
      </picture>
    </main>
  )
}
