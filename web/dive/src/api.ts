// Wrapper for go API

// API_URL is empty when running locally - Vite handles forwarding
// Production builds read it from .env.production (https://api.rktube.io)
export const API_URL = import.meta.env.VITE_API_URL ?? ''

// fetch for API calls: adds the API address, and attaches the sign-in cookie.
// Browsers only send cookies to another site when asked to (credentials: 'include').
export function apiFetch(path: string, init?: RequestInit) {
  return fetch(API_URL + path, { ...init, credentials: 'include' })
}
