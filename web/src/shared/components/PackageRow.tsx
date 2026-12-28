import { Link } from 'react-router'
import { Logo } from './Logo'

export function PackageRow({ to, name, logo, tag }: { to: string; name: string; logo?: string; tag?: string }) {
  return (
    <li className="border-b">
      <Link to={to} className="group flex items-center gap-4 px-2 py-3 hover:bg-muted">
        <Logo src={logo} name={name} />
        <span className="mr-auto font-medium">{name}</span>
        {tag && <span className="font-mono text-xs text-muted-foreground">{tag}</span>}
        <span aria-hidden className="text-primary transition-transform group-hover:translate-x-1">
          →
        </span>
      </Link>
    </li>
  )
}
