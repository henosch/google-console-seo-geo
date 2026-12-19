// Settings read on the server at request time (Docker image: config/default.env
// and custom.env), so they can change without rebuilding the frontend.
const env: Record<string, string | undefined> =
  (globalThis as { process?: { env: Record<string, string | undefined> } }).process?.env ?? {};

// Internal URL of the Go API for server-side fetches (set by the entrypoint).
export const apiUrl = env.API_URL || import.meta.env.PUBLIC_API_URL || 'http://localhost:8080';

// Release of the running Docker image (APP_VERSION), "dev" outside Docker.
export const appVersion = env.APP_VERSION || 'dev';

// Public site URL for canonical and Open Graph URLs.
export const siteUrl = (env.SITE_URL || import.meta.env.SITE || 'https://seo-crawler.example.com').replace(/\/+$/, '');
