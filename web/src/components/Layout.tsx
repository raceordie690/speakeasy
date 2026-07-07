import { Link, useNavigate } from 'react-router-dom'
import type { ReactNode } from 'react'
import { useLogout, useMe } from '../api/hooks'

export function Layout({ children }: { children: ReactNode }) {
  const { data: me } = useMe()
  const logout = useLogout()
  const navigate = useNavigate()

  return (
    <div className="min-h-screen">
      <header className="sticky top-0 z-10 border-b border-hairline bg-plane/90 backdrop-blur">
        <div className="mx-auto flex h-14 max-w-7xl items-center justify-between px-4">
          <Link to="/" className="flex items-baseline gap-2">
            <span className="text-lg font-semibold tracking-tight">
              speak<span className="text-accent">easy</span>
            </span>
            <span className="hidden text-xs text-muted sm:inline">loudspeaker CAD</span>
          </Link>
          {me && (
            <div className="flex items-center gap-3">
              <span className="text-sm text-ink-2">{me.display_name || me.email}</span>
              <button
                className="btn-ghost px-2.5 py-1.5 text-xs"
                onClick={() => logout.mutate(undefined, { onSuccess: () => navigate('/login') })}
              >
                Sign out
              </button>
            </div>
          )}
        </div>
      </header>
      <main className="mx-auto max-w-7xl px-4 py-6">{children}</main>
    </div>
  )
}
