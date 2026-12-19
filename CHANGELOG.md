# Changelog

All notable changes to the Docker image `monzal/google-console-seo-geo` and this repository.
Versions follow [Semantic Versioning](https://semver.org/); every release is published as a Docker
tag (`monzal/google-console-seo-geo:<version>`, plus `latest`) and a GitHub release with the
CI/CD CLI binaries. The running version is shown in the footer of the web UI and in `/api/health`.

## [1.0.1] — 2026-12-19

### CI/CD CLI and GitHub Action

- Fixed the GitHub Action failing with a configuration error when an input contains spaces, such as
  `start-cmd: "npm run dev"`.
- Servers started with `start_cmd` / `--start-cmd` are now stopped completely after the scan and on
  Ctrl+C, including the processes they started themselves (npm → node).
- The GitHub Action stops with an error when the CLI download fails.

### Documentation

- README: CLI installation, `custom.env` with plain `docker run`, complete examples for the config
  file, multiple servers and GitHub Actions.

No changes to the web app; the Docker image only carries the new version number.

## [1.0.0] — 2026-12-19

First release of the standalone Docker image.

### Docker image

- One image for `linux/amd64` and `linux/arm64`; the container is its own web server: web UI and
  API on one port, no Apache, Caddy or nginx required.
- HTTPS built in: automatic Let's Encrypt certificates (`ACME_DOMAINS`), existing certbot
  certificates (`LETSENCRYPT_DOMAIN`, renewals picked up without restart) or any certificate
  (`TLS_CERT_FILE` / `TLS_KEY_FILE`); plain HTTP is redirected to HTTPS.
- Configuration in `config/default.env` (every setting, documented) and an optional
  `config/custom.env` that overrides it; no rebuild needed for any setting.
- `BASE_PATH` (e.g. `/seo`) is applied at container start instead of build time.
- Default ports 9911 (app) and 9980 (HTTP redirect); `PUBLIC_PORT`, `PUBLIC_HTTP_PORT`,
  `BIND_ADDRESS`, `CRAWL_WORKERS`, `API_RATE_LIMIT` configurable.
- Runs as an unprivileged user; `tini` as init; the container exits (and Docker restarts it)
  when a process dies.
- Job history in the `/app/data` volume (`DB_PATH`), kept across updates.
- `TRUST_PROXY=false` by default: forged `X-Forwarded-For` headers are ignored, so the rate limit
  and the PageSpeed budget cannot be bypassed; set `true` behind a reverse proxy.
- `install.sh` sets up the container alone (HTTP, Let's Encrypt or certbot) or behind an existing
  Caddy or Apache with a single proxy rule, and writes `config/custom.env`.

### Google and Search Console

- Every rule has a basis: Google (Search Central documentation), Bing, SEO rule of thumb or
  GEO / AI; shown as badges in the rule picker and the report.
- Search Console category: 28 rules for the problems Search Console reports (page indexing,
  sitemaps, HTTPS, Core Web Vitals, rich results), each with the report it appears in and the fix.
- Google-weighted SEO score: Google rules weigh 2.5x, each distinct Google issue costs fixed points
  by severity (Search Console issues 1.5x); rules of thumb weigh less.
- New checks: soft 404, noindex/nosnippet, JS-dependent content, sitemap URLs that are noindex,
  required properties for rich results, site name, favicon, `/index.html` duplicates with fix
  snippets.
- Bing & Copilot category: sitemap in robots.txt, lastmod, noarchive/nocache, Bing Webmaster Tools.

### Core Web Vitals and mobile

- Optional PageSpeed Insights: LCP, INP, CLS (Chrome UX Report field data, Lighthouse lab values
  otherwise) and tap targets; outside visitors share a daily budget, LAN and own hosts are
  unlimited.
- Mobile checks for zoom and base font size.

### Ads, analytics and GEO

- Ads & AdSense and Analytics & Tracking categories (ads.txt, consent/CMP, consent mode v2,
  Universal Analytics leftovers, duplicate tags); scored only on sites that use them.
- Privacy policy detection inside an imprint page; GEO and image checks.
- Links behind bot challenges and hosts blocked by a DNS ad blocker are not reported as broken.

### Web UI

- New start page: quick presets below the domain field, recent audits (stored in the browser).
- Report: score overview with key figures, category sidebar, sticky filter bar with text search,
  filters for Google, Search Console and severity, expand/collapse, CSV / AI fix list / PDF.
- Dark design by default, light theme switchable.
- Remaining time of the site analysis during a crawl; reliable progress stream behind proxies.
