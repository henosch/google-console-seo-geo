// Prefixes root-relative paths with the Astro `base` (BASE_PATH; the Docker image sets it at start).
// With the default base "/" this returns the path unchanged.
const BASE = (import.meta.env.BASE_URL || '/').replace(/\/+$/, '');

export function withBase(path: string): string {
  return BASE + (path.startsWith('/') ? path : `/${path}`);
}
