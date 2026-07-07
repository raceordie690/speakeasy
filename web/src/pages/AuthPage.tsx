import { useState } from 'react'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from 'react-router-dom'
import { api, ApiError } from '../api/client'
import type { User } from '../api/types'
import { ErrorText, Field, Spinner } from '../components/ui'

export function AuthPage({ mode }: { mode: 'login' | 'register' }) {
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [displayName, setDisplayName] = useState('')
  const navigate = useNavigate()
  const qc = useQueryClient()

  const submit = useMutation({
    mutationFn: () =>
      mode === 'login'
        ? api<User>('POST', '/api/v1/auth/login', { email, password })
        : api<User>('POST', '/api/v1/auth/register', { email, password, display_name: displayName }),
    onSuccess: (user) => {
      qc.setQueryData(['me'], user)
      navigate('/')
    },
  })
  const err = submit.error instanceof ApiError ? submit.error.message : submit.error ? 'something went wrong' : null

  return (
    <div className="flex min-h-screen items-center justify-center px-4">
      <div className="w-full max-w-sm">
        <div className="mb-6 text-center">
          <h1 className="text-2xl font-semibold tracking-tight">
            speak<span className="text-accent">easy</span>
          </h1>
          <p className="mt-1 text-sm text-muted">Loudspeaker enclosure CAD</p>
        </div>
        <form
          className="card flex flex-col gap-4 p-6"
          onSubmit={(e) => {
            e.preventDefault()
            submit.mutate()
          }}
        >
          <h2 className="text-base font-medium">{mode === 'login' ? 'Sign in' : 'Create your account'}</h2>
          {mode === 'register' && (
            <Field label="Display name">
              <input className="input" value={displayName} onChange={(e) => setDisplayName(e.target.value)} />
            </Field>
          )}
          <Field label="Email">
            <input
              className="input" type="email" required autoComplete="email"
              value={email} onChange={(e) => setEmail(e.target.value)}
            />
          </Field>
          <Field label="Password" hint={mode === 'register' ? 'At least 8 characters' : undefined}>
            <input
              className="input" type="password" required
              autoComplete={mode === 'login' ? 'current-password' : 'new-password'}
              value={password} onChange={(e) => setPassword(e.target.value)}
            />
          </Field>
          <ErrorText>{err}</ErrorText>
          <button className="btn-primary" type="submit" disabled={submit.isPending}>
            {submit.isPending ? <Spinner /> : mode === 'login' ? 'Sign in' : 'Create account'}
          </button>
          <button
            type="button"
            className="text-sm text-muted hover:text-ink-2"
            onClick={() => navigate(mode === 'login' ? '/register' : '/login')}
          >
            {mode === 'login' ? 'No account? Create one' : 'Already registered? Sign in'}
          </button>
        </form>
      </div>
    </div>
  )
}
