export function Logo({ src, name }: { src?: string; name: string }) {
  if (src) return <img src={src} alt="" loading="lazy" className="size-10 rounded-md object-contain" />
  return (
    <span aria-hidden className="grid size-10 shrink-0 place-items-center border font-mono text-lg uppercase">
      {name.charAt(0)}
    </span>
  )
}
