import { useMutation } from '@tanstack/react-query'
import { Link, Navigate, useLocation, useNavigate } from 'react-router'
import { ApiError } from '@/api/client'
import type { RegisterRequest } from '@/api/types'
import { Button } from '@/components/Button'
import { Field } from '@/components/Field'
import { useAuth } from '@/lib/auth'
import { authService } from '@/services/authService'
import { AuthFrame } from './Login'

export default function Register() {
  const { user, login } = useAuth()
  const navigate = useNavigate()
  const from = (useLocation().state as { from?: string } | null)?.from

  // Registration returns the user but no token, so sign in right after with the same credentials.
  const mutation = useMutation({
    mutationFn: async (body: RegisterRequest) => {
      await authService.register(body)
      return login({ email: body.email, password: body.password })
    },
    onSuccess: () => navigate(from ?? '/games', { replace: true }),
  })

  if (user && !mutation.isSuccess) return <Navigate to="/" replace />
  const error = mutation.error instanceof ApiError ? mutation.error : null
  const f = error?.fields ?? {}

  return (
    <AuthFrame title="Create your account">
      <form
        className="flex flex-col gap-5"
        onSubmit={(e) => {
          e.preventDefault()
          const form = new FormData(e.currentTarget)
          const v = (k: string) => String(form.get(k)).trim()
          mutation.mutate({ firstName: v('firstName'), lastName: v('lastName'), email: v('email'), password: String(form.get('password')) })
        }}
      >
        <div className="grid gap-5 sm:grid-cols-2">
          <Field label="First name" name="firstName" autoComplete="given-name" required autoFocus error={f.firstName} />
          <Field label="Last name" name="lastName" autoComplete="family-name" required error={f.lastName} />
        </div>
        <Field label="E-mail" name="email" type="email" autoComplete="email" required error={f.email} />
        <Field
          label="Password"
          name="password"
          type="password"
          autoComplete="new-password"
          minLength={8}
          required
          hint="At least 8 characters."
          error={f.password}
        />
        {error && !Object.keys(f).length && (
          <p role="alert" className="text-sm text-danger">
            {error.status === 409 ? 'An account with this e-mail already exists. Log in instead.' : error.message}
          </p>
        )}
        <Button type="submit" size="lg" loading={mutation.isPending}>
          Create account
        </Button>
      </form>
      <p className="mt-8 text-sm text-ink-2">
        Already have an account?{' '}
        <Link to="/login" state={{ from }} className="text-ink underline underline-offset-4">
          Log in
        </Link>
      </p>
    </AuthFrame>
  )
}
