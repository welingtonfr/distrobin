import { Outlet } from 'react-router'

export function EmbedLayout() {
  return (
    <main className="mx-auto max-w-5xl p-4">
      <Outlet />
    </main>
  )
}
