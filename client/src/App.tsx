import { useEffect, useState, type SyntheticEvent } from 'react'
import { api, shortLink, type ShortURL } from './api'
import './App.css'

function App() {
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
    <main>
      <header className="masthead">
        <h1>
          snip<span className="accent">.</span>
        </h1>
        <p>Paste a long URL and get a short one back.</p>
      </header>

      <form className="shorten-form" onSubmit={handleSubmit}>
        <input
          type="url"
          placeholder="https://example.com/very/long/link"
          value={url}
          onChange={(e) => setUrl(e.target.value)}
          required
        />
        <button type="submit" disabled={loading}>
          {loading ? 'Shortening…' : 'Shorten'}
        </button>
      </form>

      {error && <p className="error">{error}</p>}

      <section className="links">
        {links.length === 0 && !error ? (
          <p className="empty">No links yet — shorten one above.</p>
        ) : (
          links.map((link) => (
            <article className="link-card" key={link.id}>
              <div className="link-info">
                <a
                  className="short"
                  href={shortLink(link.short)}
                  target="_blank"
                  rel="noreferrer"
                >
                  /{link.short}
                </a>
                <span className="original" title={link.original}>
                  {link.original}
                </span>
              </div>

              <div className="link-meta">
                <span className="clicks">{link.clicks} clicks</span>
                <button
                  className="ghost"
                  onClick={() => handleCopy(link.short)}
                >
                  {copied === link.short ? 'Copied!' : 'Copy'}
                </button>
                <button
                  className="ghost danger"
                  onClick={() => handleDelete(link.short)}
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

export default App
