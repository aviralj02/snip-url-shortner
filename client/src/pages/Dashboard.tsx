import { useEffect, useState, type SyntheticEvent } from 'react'
import { api, shortLink, type ShortURL } from '../api'
import { useAuth } from '../context/AuthContext'

export default function Dashboard() {
  const { user, logout } = useAuth()
  const [url, setUrl] = useState('')
  const [links, setLinks] = useState<ShortURL[]>([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [copied, setCopied] = useState<string | null>(null)

  useEffect(() => {
    api
      .list()
      .then(setLinks)
      .catch((e) => setError(e.message))
  }, [])

  const handleSubmit = async (e: SyntheticEvent) => {
    e.preventDefault()
    if (!url.trim()) return
    setLoading(true)
    setError(null)
    try {
      const created = await api.shorten(url.trim())
      setLinks((prev) => [created, ...prev])
      setUrl('')
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Something went wrong')
    } finally {
      setLoading(false)
    }
  }

  const handleDelete = async (short: string) => {
    try {
      await api.remove(short)
      setLinks((prev) => prev.filter((l) => l.short !== short))
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Failed to delete')
    }
  }

  const handleCopy = async (short: string) => {
    await navigator.clipboard.writeText(shortLink(short))
    setCopied(short)
    setTimeout(() => setCopied(null), 1500)
  }

  return (
    <main className="flex flex-col gap-6 py-12 pb-16">
      {/* Header */}
      <header className="flex flex-col gap-1">
        <div className="flex items-center justify-between">
          <h1 className="text-[40px] font-medium text-heading m-0 tracking-tight">
            snip<span className="text-accent">.</span>
          </h1>
          <div className="flex items-center gap-2.5">
            <span className="text-sm text-muted">{user?.email}</span>
            <button
              onClick={logout}
              className="text-[13px] px-2.5 py-1.5 rounded-md border border-rim bg-page text-heading cursor-pointer hover:border-accent transition-colors"
            >
              Sign out
            </button>
          </div>
        </div>
        <p className="text-[15px] text-muted">
          Paste a long URL and get a short one back.
        </p>
      </header>

      {/* Shorten form */}
      <form className="flex gap-2" onSubmit={handleSubmit}>
        <input
          type="url"
          placeholder="https://example.com/very/long/link"
          value={url}
          onChange={(e) => setUrl(e.target.value)}
          required
          className="flex-1 text-base px-3.5 py-3 rounded-lg border border-rim bg-page text-heading placeholder:text-muted focus:outline-none focus:border-accent transition-colors"
        />
        <button
          type="submit"
          disabled={loading}
          className="text-base font-medium px-5 py-3 rounded-lg border-0 text-white bg-accent cursor-pointer disabled:opacity-60 disabled:cursor-default transition-opacity"
        >
          {loading ? 'Shortening…' : 'Shorten'}
        </button>
      </form>

      {error && (
        <p className="text-red-400 text-[15px] text-center">{error}</p>
      )}

      {/* Link list */}
      <section className="flex flex-col gap-2.5">
        {links.length === 0 && !error ? (
          <p className="text-center text-[15px] text-muted py-6">
            No links yet — shorten one above.
          </p>
        ) : (
          links.map((link) => (
            <article
              key={link.id}
              className="flex items-center justify-between gap-4 px-4 py-3.5 border border-rim rounded-xl bg-surface max-sm:flex-col max-sm:items-stretch"
            >
              <div className="flex flex-col gap-0.5 min-w-0">
                <a
                  href={shortLink(link.short)}
                  target="_blank"
                  rel="noreferrer"
                  className="font-mono text-base font-medium text-accent no-underline hover:underline"
                >
                  /{link.short}
                </a>
                <span
                  className="text-[13px] text-muted truncate"
                  title={link.original}
                >
                  {link.original}
                </span>
              </div>

              <div className="flex items-center gap-2 shrink-0">
                <span className="text-[13px] text-muted whitespace-nowrap">
                  {link.clicks} clicks
                </span>
                <button
                  onClick={() => handleCopy(link.short)}
                  className="text-[13px] px-2.5 py-1.5 rounded-md border border-rim bg-page text-heading cursor-pointer hover:border-accent transition-colors"
                >
                  {copied === link.short ? 'Copied!' : 'Copy'}
                </button>
                <button
                  onClick={() => handleDelete(link.short)}
                  className="text-[13px] px-2.5 py-1.5 rounded-md border border-rim bg-page text-heading cursor-pointer hover:border-red-400 hover:text-red-400 transition-colors"
                >
                  Delete
                </button>
              </div>
            </article>
          ))
        )}
      </section>
    </main>
  )
}
