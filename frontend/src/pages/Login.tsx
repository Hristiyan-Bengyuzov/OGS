import type { ReactNode } from 'react'
import { useMutation } from '@tanstack/react-query'
import { Link, Navigate, useLocation, useNavigate } from 'react-router'
import { ApiError } from '@/api/client'
import type { LoginRequest } from '@/api/types'
import { Button } from '@/components/Button'
import { Field } from '@/components/Field'
import { useAuth } from '@/lib/auth'

export function AuthFrame({ title, children }: { title: string; children: ReactNode }) {
  return (
    <div className="mx-auto flex min-h-[calc(100dvh-9rem)] w-full max-w-md flex-col justify-center px-5 py-14">
      <h1 className="mb-8 text-4xl font-bold">{title}</h1>
      {children}
    </div>
  )
}

export default function Login() {
  const { user, login } = useAuth()
  const navigate = useNavigate()
  const from = (useLocation().state as { from?: string } | null)?.from
  const mutation = useMutation({
    mutationFn: (body: LoginRequest) => login(body),
    onSuccess: (u) => navigate(from ?? (u.role === 'administrator' ? '/admin/dashboard' : '/'), { replace: true }),
  })

  if (user && !mutation.isSuccess) return <Navigate to="/" replace />
  const error = mutation.error instanceof ApiError ? mutation.error : null

  return (
    <AuthFrame title="Log in">
      <form
        className="flex flex-col gap-5"
        onSubmit={(e) => {
          e.preventDefault()
          const form = new FormData(e.currentTarget)
          mutation.mutate({ email: String(form.get('email')).trim(), password: String(form.get('password')) })
        }}
      >
        <Field label="E-mail" name="email" type="email" autoComplete="email" required autoFocus error={error?.fields.email} />
        <Field
          label="Password"
          name="password"
          type="password"
          autoComplete="current-password"
          required
          error={error?.fields.password}
        />
        {error && !Object.keys(error.fields).length && (
          <p role="alert" className="text-sm text-danger">
            {error.status === 401 ? 'The e-mail or password is wrong.' : error.message}
          </p>
        )}
        <Button type="submit" size="lg" loading={mutation.isPending}>
          Log in
        </Button>
      </form>
      <p className="mt-8 text-sm text-ink-2">
        New to OGS?{' '}
        <Link to="/register" state={{ from }} className="text-ink underline underline-offset-4">
          Create an account
        </Link>
      </p>
    </AuthFrame>
  )
}
