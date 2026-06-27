// Thin wrapper around fetch for talking to the Go backend.
// In development, Vite proxies `/api` to http://localhost:8080 (see vite.config.ts).

import type {
  Profile,
  About,
  SkillGroup,
  Project,
  Certificate,
  Contact,
} from '@/types'

const BASE = '/api'

// Cache resolved responses and de-duplicate in-flight requests so that each
// endpoint is fetched at most once. Without this, every route navigation
// re-mounts a view and re-fetches, making the page visibly reload its data.
const cache = new Map<string, unknown>()
const inflight = new Map<string, Promise<unknown>>()

async function getJSON<T>(path: string): Promise<T> {
  if (cache.has(path)) {
    return cache.get(path) as T
  }
  if (inflight.has(path)) {
    return inflight.get(path) as Promise<T>
  }

  const request = fetch(`${BASE}${path}`)
    .then(async (res) => {
      if (!res.ok) {
        throw new Error(`Request failed (${res.status}): ${path}`)
      }
      const data = (await res.json()) as T
      cache.set(path, data)
      return data
    })
    .finally(() => {
      inflight.delete(path)
    })

  inflight.set(path, request)
  return request
}

export const api = {
  profile: () => getJSON<Profile>('/profile'),
  about: () => getJSON<About>('/about'),
  skills: () => getJSON<SkillGroup[]>('/skills'),
  projects: () => getJSON<Project[]>('/projects'),
  certificates: () => getJSON<Certificate[]>('/certificates'),
  contact: () => getJSON<Contact>('/contact'),
  cvUrl: `${BASE}/cv`,
}
