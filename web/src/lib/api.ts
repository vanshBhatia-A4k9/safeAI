import type { Catalog, Dashboard, Filters, QualityReport } from './types'

class APIError extends Error {
  status: number
  constructor(message: string, status: number) {
    super(message)
    this.status = status
  }
}

function delay(signal?: AbortSignal) {
  return new Promise<void>((resolve, reject) => {
    if (signal?.aborted) { reject(signal.reason); return }
    const onAbort = () => { clearTimeout(timer); reject(signal?.reason) }
    const timer = setTimeout(() => { signal?.removeEventListener('abort', onAbort); resolve() }, 1000)
    signal?.addEventListener('abort', onAbort, { once: true })
  })
}

async function getJSON<T>(path: string, signal?: AbortSignal, attempts = 1): Promise<T> {
  for (let attempt = 1; ; attempt += 1) {
    try {
      const response = await fetch(path, { signal })
      if (!response.ok) {
        const body = await response.json().catch(() => null) as { error?: string } | null
        throw new APIError(body?.error ?? `The API returned HTTP ${response.status}.`, response.status)
      }
      return await response.json() as T
    } catch (error) {
      if (signal?.aborted || attempt >= attempts || (error instanceof APIError && error.status < 500)) throw error
      await delay(signal)
    }
  }
}

export const getCatalog = (signal?: AbortSignal) => getJSON<Catalog>('/api/services', signal, 30)
export const getQuality = (signal?: AbortSignal) => getJSON<QualityReport>('/api/data-quality', signal, 30)
export function getDashboard(filters: Filters, signal?: AbortSignal) {
  const query = new URLSearchParams()
  for (const [key, value] of Object.entries(filters)) if (value) query.set(key, value)
  return getJSON<Dashboard>(`/api/dashboard?${query}`, signal, 3)
}
