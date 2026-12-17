// Prefixes root-relative paths with the Astro `base` (set via BASE_PATH at build time).
// With the default base "/" this returns the path unchanged.
const BASE = (import.meta.env.BASE_URL || '/').replace(/\/+$/, '');

export function withBase(path: string): string {
  return BASE + (path.startsWith('/') ? path : `/${path}`);
}
