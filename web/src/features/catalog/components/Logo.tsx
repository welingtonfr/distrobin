import { publicLogoUrl, type PublicPackage } from '../api'

export function Logo({ of }: { of: PublicPackage }) {
  if (of.hasLogo) return <img src={publicLogoUrl(of)} alt="" loading="lazy" className="size-10 rounded-md object-contain" />
  return (
    <span aria-hidden className="grid size-10 shrink-0 place-items-center border font-mono text-lg uppercase">
      {of.name.charAt(0)}
    </span>
  )
}
