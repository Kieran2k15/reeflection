import logoIcon from '../assets/logo-icon.svg'
import logoWide from '../assets/logo-wide.svg'
import logoWideDark from '../assets/logo-wide-dark.svg'

export function Logo({ height = 44 }: { height?: number }) {
  return (
    <picture>
      <source srcSet={logoWideDark} media="(prefers-color-scheme: dark)" />
      <img src={logoWide} height={height} alt="Reeflection" />
    </picture>
  )
}

export function LogoIcon({ size = 32 }: { size?: number }) {
  return <img src={logoIcon} width={size} height={size} alt="Reeflection" />
}
