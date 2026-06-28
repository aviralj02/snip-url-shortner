import { useState, type SyntheticEvent } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { useAuth } from '../context/AuthContext'

export default function Register() {
  const { register } = useAuth()
  const navigate = useNavigate()
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState<string | null>(null)
  const [loading, setLoading] = useState(false)

  const handleSubmit = async (e: SyntheticEvent) => {
    e.preventDefault()
    setLoading(true)
    setError(null)
    try {
      await register(email, password)
      navigate('/')
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Registration failed')
    } finally {
      setLoading(false)
    }
  }

  return (
    <main className="flex items-center justify-center min-h-svh py-6">
      <div className="w-full max-w-sm flex flex-col gap-5 p-9 border border-rim rounded-2xl bg-surface">
        <h1 className="text-4xl font-medium text-heading text-center m-0">
          snip<span className="text-accent">.</span>
        </h1>
        <p className="text-[15px] text-muted text-center -mt-3">
          Create your account
        </p>

        <form className="flex flex-col gap-3.5" onSubmit={handleSubmit}>
          <label className="flex flex-col gap-1.5 text-sm font-medium text-heading">
            Email
            <input
              type="email"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              required
              autoFocus
              className="text-[15px] px-3 py-2.5 rounded-lg border border-rim bg-page text-heading focus:outline-none focus:border-accent transition-colors"
            />
          </label>
          <label className="flex flex-col gap-1.5 text-sm font-medium text-heading">
            Password
            <input
              type="password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              required
              minLength={8}
              className="text-[15px] px-3 py-2.5 rounded-lg border border-rim bg-page text-heading focus:outline-none focus:border-accent transition-colors"
            />
          </label>

          {error && (
            <p className="text-red-400 text-[15px] text-center">{error}</p>
          )}

          <button
            type="submit"
            disabled={loading}
            className="w-full text-base font-medium py-3 rounded-lg border-0 text-white bg-accent cursor-pointer disabled:opacity-60 disabled:cursor-default transition-opacity"
          >
            {loading ? 'Creating account…' : 'Create account'}
          </button>
        </form>

        <p className="text-sm text-muted text-center">
          Already have an account?{' '}
          <Link to="/login" className="text-accent no-underline hover:underline">
            Sign in
          </Link>
        </p>
      </div>
    </main>
  )
}
