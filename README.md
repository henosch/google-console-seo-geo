<p align="center">
  <img src="web/public/screenshots/home.png" alt="Google Console SEO &amp; GEO — Home" width="700" />
</p>

<h1 align="center">Google Console SEO &amp; GEO</h1>

<p align="center">
  <strong>Open-source website auditor for SEO and AI search readiness</strong>
</p>

<p align="center">
  <a href="https://github.com/henosch/google-console-seo-geo/actions/workflows/ci.yml"><img src="https://github.com/henosch/google-console-seo-geo/actions/workflows/ci.yml/badge.svg?branch=master" alt="CI" /></a>
  <a href="https://github.com/henosch/google-console-seo-geo/blob/master/LICENSE"><img src="https://img.shields.io/github/license/henosch/google-console-seo-geo" alt="License" /></a>
  <a href="https://github.com/henosch/google-console-seo-geo/releases"><img src="https://img.shields.io/github/v/release/henosch/google-console-seo-geo?include_prereleases" alt="Release" /></a>
  <img src="https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go" alt="Go" />
  <img src="https://img.shields.io/badge/Astro-6-BC52EE?logo=astro" alt="Astro" />
</p>

<p align="center">
  <a href="https://henosch.github.io/google-console-seo-geo/">Website</a> •
  <a href="#quick-start">Quick Start</a> •
  <a href="#features">Features</a> •
  <a href="#screenshots">Screenshots</a> •
  <a href="#cicd-sdk">CI/CD SDK</a> •
  <a href="#api-reference">API</a> •
  <a href="#contributing">Contributing</a>
</p>

---

Analyze any website with **187 checks in 19 categories**: Google Search Central requirements, the problems **Google Search Console** reports, **Core Web Vitals** from PageSpeed Insights, Bing & Copilot, technical and on-page SEO, structured data, security, ads and analytics, and **generative engine optimization (GEO)** for AI search. Every finding says whether it comes from Google, Bing or is an SEO rule of thumb, and how to fix it. Export reports for your team or feed them directly to AI agents.

Built with **Go** (backend) and **Astro** (frontend). Includes a **CI/CD SDK** to catch SEO regressions before they reach production.

## Features

- **187 audit rules** across 19 categories, each marked by its basis: **Google** (80), **Bing** (4), **SEO rule of thumb** (61) or **GEO / AI** (42)
- **Search Console issues** — 28 rules find what Google Search Console reports (page indexing: 404, soft 404, noindex, blocked by robots.txt, redirects, duplicates without canonical; sitemaps; HTTPS; Core Web Vitals; rich results) before Google lists it, with the fix for each. No Search Console access needed
- **Google-weighted SEO score** — every distinct Google issue costs fixed points by severity, Search Console issues 1.5x; rules of thumb weigh less. A site with a dozen Google problems cannot score an A
- **Core Web Vitals** — optional [PageSpeed Insights](https://developers.google.com/speed/docs/insights/v5/get-started) integration: LCP, INP, CLS (real-user data from the Chrome UX Report when available, Lighthouse lab values otherwise) plus mobile tap targets, with a per-day budget for outside visitors
- **Bing & Copilot** — sitemap discovery and lastmod, noarchive/nocache, Bing Webmaster Tools verification
- **GEO and Agent Readiness** — AI crawler access, llms.txt, citability, entity authority, agent discovery files; separate scores
- **Ads & Analytics** — ads.txt, AdSense consent (CMP), consent mode v2, legacy Universal Analytics; scored only on sites that use ads or tracking
- **Report filters** — one click for *Google only*, *Search Console* or a severity (critical/high/medium/low); filters combine
- **Real-time progress** — live issues via Server-Sent Events, plus a countdown for the site analysis phase
- **Rule presets** — Search Console, Google only, Full Scan, Essential, Blog, E-Commerce, Video, Landing Page, Technical, GEO, Bing, Analytics, AdSense
- **Export** as CSV or Markdown (AI-agent-friendly); all findings are selected, narrow it to Google or Search Console with one click
- **Fix snippets** — e.g. the Apache/nginx redirect for `/index.html` duplicates
- **Ad-blocker aware** — links behind bot challenges (Cloudflare, captcha) and hosts blocked by a DNS ad blocker on the crawler's network are not reported as broken
- **CI/CD SDK** — standalone CLI binary for deployment pipelines
- **Localhost crawling** — test your dev server before deploying
- **Self-hosting** — Docker image, interactive installer for Caddy or Apache, subpath hosting (e.g. `/seo`)

## Screenshots

### Audit Report

<p align="center">
  <img src="web/public/screenshots/report.png" alt="Audit Report" width="700" />
</p>

### Documentation

<p align="center">
  <img src="web/public/screenshots/docs.png" alt="Documentation" width="700" />
</p>

## Quick Start

### Prerequisites

- **Go** 1.26.2+
- **Node.js** 22.12+ (Astro 6)

### Install and run

```bash
git clone https://github.com/henosch/google-console-seo-geo.git
cd booltools-seo-crawler

# Install dependencies
go mod tidy
cd web && npm install && cd ..

# Terminal 1 — Backend (port 8080)
make dev

# Terminal 2 — Frontend (port 4321)
make web-dev
```

Open **http://localhost:4321** in your browser.

### Run with Docker

```bash
docker compose up --build -d
curl localhost:8080/api/health
```

The API listens on `127.0.0.1:8080`, the UI on `127.0.0.1:14321`.

### Install behind Caddy or Apache

```bash
./install.sh             # interactive (English/German, follows LANG)
./install.sh --dry-run   # only write the generated files to ./install-out/
./install.sh --yes       # take presets from SEO_* environment variables
```

The installer asks for the reverse proxy (Caddy, Apache or none), domain, public path (`/` or a subpath such as `/seo`) and access protection (Basic Auth and/or IP ranges), optionally sets up PageSpeed Insights, builds the container and writes, validates and reloads the proxy config. All `SEO_*` presets are listed in the header of `install.sh`; keep your real values in a git-ignored wrapper such as `install.local.sh`. See `info.txt` (Caddy) and `apache_info.txt` (Apache subpath) for manual setups.

`BASE_PATH` and `SITE_URL` are build arguments: changing the path needs a rebuild (`docker-compose.override.yml`, see `docker-compose.override.yml.example`).

### PageSpeed Insights (optional)

Copy `seo-crawler.env.example` to `seo-crawler.env` (git-ignored; the installer can write it) and set a free API key from the Google Cloud console ("PageSpeed Insights API"):

| Variable | Meaning |
| -------- | ------- |
| `PAGESPEED_API_KEY` | Enables `cwv_lcp`, `cwv_inp`, `cwv_cls` and `mobile_tap_targets`; without it they are skipped |
| `PAGESPEED_EXTERNAL_DAILY_LIMIT` | Crawls per day that may use PageSpeed for outside clients (together); empty = unlimited. Beyond it crawls run without PageSpeed |
| `PAGESPEED_UNLIMITED_CIDRS` | Extra unlimited ranges; loopback and private networks always are |
| `PAGESPEED_UNLIMITED_HOSTS` | Host names whose current IPs are unlimited (e.g. a DynDNS name) |

The client IP is the last `X-Forwarded-For` entry (the one your proxy appends). The report shows whether a crawl was measured ("Measured with PageSpeed Insights" or "Not measured"). Never commit `seo-crawler.env`.

## How It Works

1. Enter a domain (e.g. `example.com` or `localhost:3000`)
2. Optionally select a **rule preset** (e.g. *Search Console issues* or *Google rules only*) or pick individual rules
3. Click **Analyze** — watch real-time progress with live issues
4. Review the report: SEO and GEO scores, Core Web Vitals, what Search Console will report, and the findings grouped by category with severity and basis badges
5. Filter by *Google only*, *Search Console* or severity, then **export** as CSV or Markdown

## Google, Search Console and scoring

Every rule has a basis, shown as a badge in the rule picker and the report:

| Basis | Meaning | Score |
| ----- | ------- | ----- |
| **Google** | Documented by Google (Search Central, Core Web Vitals, AdSense/consent policies) | Full weight, plus a fixed penalty per distinct issue: critical 10, high 6, medium 3, low 1 (warnings half); critical issues also cap the score |
| **Search Console** | A Google rule whose problem appears in a Search Console report (page indexing, sitemaps, Core Web Vitals, HTTPS, enhancements) | Like Google, penalty 1.5x |
| **Bing** | Bing Webmaster Guidelines (Bing powers Copilot) | 0.7x |
| **SEO rule of thumb** | Common practice Google does not require (title lengths, word counts, social tags, ...) | 0.4x, no penalty |
| **GEO / AI** | AI search and agent readiness | Separate GEO and Agent Readiness scores |

The crawler has no access to your Search Console. It finds the causes of what Search Console would report, so you can fix them before Google lists them. Search Console's Mobile Usability report and Lighthouse's font-size audit are retired, so mobile readability checks (font size, zoom, tap targets) are rules of thumb.

## Architecture

```
booltools-seo-crawler/
├── cmd/
│   ├── server/              # Web server entry point
│   └── seo-crawler/         # CLI/SDK binary
├── internal/
│   ├── api/                 # HTTP handlers, router, middleware
│   ├── application/         # Use cases, DTOs
│   ├── domain/              # Entities, value objects, repository interfaces
│   └── infrastructure/
│       ├── analyzer/        # 187 rule implementations by category
│       ├── crawler/         # Colly-based web crawler
│       ├── pagespeed/       # PageSpeed Insights client and daily budget
│       ├── persistence/     # SQLite repository
│       └── queue/           # Worker pool, SSE progress broker
├── tests/                   # Unit tests (mirrors internal/ structure)
├── web/                     # Astro frontend (SSR)
├── .github/                 # CI workflows, PR/issue templates
├── Dockerfile
└── Makefile
```

| Layer       | Technology                             |
| ----------- | -------------------------------------- |
| Backend     | Go, Chi router, Colly crawler, Goquery |
| Database    | SQLite (modernc.org/sqlite, WAL mode)  |
| Frontend    | Astro SSR with @astrojs/node           |
| Concurrency | Goroutines, worker pool, SSE streaming |
| SDK         | Standalone Go CLI binary               |

## Audit Categories

| Category             | Rules  | Checks                                                                                      |
| -------------------- | :----: | ------------------------------------------------------------------------------------------- |
| Technical SEO        |   31   | Canonical, noindex/nosnippet, soft 404, robots.txt, sitemaps (incl. noindex URLs), redirects, JS-dependent content |
| On-Page SEO          |   17   | Title, meta description, headings, images, alt text, LCP image, favicon                      |
| Performance          |   16   | Core Web Vitals (LCP, INP, CLS), page size, TTFB, compression, render blocking, broken assets |
| Social / Open Graph  |   12   | OG tags, Twitter cards                                                                      |
| Security             |   9    | HTTPS, mixed content, HSTS, CSP, security headers                                           |
| Structured Data      |   7    | JSON-LD validity, required properties for rich results, breadcrumbs, site name              |
| Links                |   7    | Internal/external links, broken links, anchor text, `/index.html` duplicates                |
| URL Structure        |   6    | Lowercase, length, special characters                                                       |
| E-E-A-T              |   6    | Author, about, contact, privacy (also inside an imprint), terms                             |
| Ads & AdSense        |   6    | ads.txt, publisher ID, consent (CMP), privacy policy, ad crawler access                     |
| Analytics & Tracking |   6    | Tools found, Universal Analytics leftovers, consent mode v2, duplicate tags                 |
| Mobile               |   5    | Viewport, zoom, font size, tap targets                                                      |
| Accessibility        |   5    | Language, charset, landmarks, link text                                                     |
| Bing & Copilot       |   4    | Sitemap in robots.txt, lastmod, noarchive/nocache, Bing Webmaster Tools                     |
| Internationalization |   3    | Hreflang validation, x-default, reciprocity                                                 |
| Duplicate Content    |   3    | Duplicate titles, descriptions, body                                                        |
| Content              |   2    | Word count, text-to-HTML ratio                                                              |
| **GEO**              | **28** | AI crawler access, llms.txt, citability, entity authority, AI-friendly structure            |
| **Agent Readiness**  | **14** | Agent discovery, markdown content, bot auth, API/OAuth/MCP discovery, agent commerce        |

Ads and Analytics count towards the SEO score only on sites that use ads or tracking.

## Rule Presets

| Preset                 | Description                                                           |
| ---------------------- | --------------------------------------------------------------------- |
| Search Console issues  | The problems Google Search Console reports                            |
| Google rules only      | Every rule based on Google documentation, no rules of thumb           |
| Full Scan              | All 187 rules                                                         |
| Essential              | Core SEO checks every site needs                                      |
| Blog / Article         | Content-heavy sites and blogs                                         |
| E-Commerce             | Product pages and transactional sites                                 |
| Video Platform         | Video-centric sites                                                   |
| Landing Page           | Single-page marketing sites                                           |
| Technical SEO          | Infrastructure and crawlability only                                  |
| GEO / AI Readiness     | AI search optimization only                                           |
| Bing & Copilot         | Bing and Copilot signals                                              |
| Analytics & Tracking   | Tracking setup and consent                                            |
| AdSense / Monetization | ads.txt, consent and ad policies                                      |

## CI/CD SDK

Catch SEO regressions in your deployment pipeline with the standalone CLI.

### Build

```bash
make build-sdk
# Output: bin/seo-crawler
```

### Usage

```bash
# Scan a running server
seo-crawler --mode=full --url=http://localhost:3000

# Auto-start server, scan, then stop
seo-crawler \
  --mode=full \
  --start-cmd="npm run dev" \
  --wait-for=http://localhost:3000 \
  --url=http://localhost:3000 \
  --fail-on=high

# Scan static HTML files
seo-crawler --mode=static --dir=./dist
```

### Multiple Servers

When your app has separate frontend and backend, start both and wait for all:

```yaml
# .seo-crawler.yml
mode: full
url: http://localhost:3000
start_cmd:
  - "go run ./cmd/server"
  - "cd web && npm run dev"
wait_for:
  - http://localhost:8080/api/health
  - http://localhost:3000
wait_timeout: 90s
fail_on: high
```

Or via CLI: `--start-cmd="cmd1,cmd2" --wait-for="url1,url2"`

### Configuration

Create `.seo-crawler.yml` in your project root:

```yaml
mode: full
url: http://localhost:3000
start_cmd: "npm run dev"
wait_for: http://localhost:3000
wait_timeout: 60s
fail_on: high
format: text
ignore:
  - uses_https
  - hsts_header
# exclude_urls:
#   - /admin/*
#   - /api/*
# only_urls:
#   - /marketplace/*
#   - /blog/*
```

### GitHub Actions (Marketplace Action)

The easiest way — use the official [Marketplace action](https://github.com/marketplace/actions/booltools-seo-crawler):

```yaml
name: SEO Audit
on: [pull_request]

jobs:
  seo:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-node@v4
        with:
          node-version: "22"
      - run: npm ci

      - name: Run SEO audit
        uses: henosch/google-console-seo-geo@v0
        with:
          mode: full
          url: http://localhost:3000
          start-cmd: "npm run dev"
          wait-for: http://localhost:3000
          fail-on: high
```

For static HTML sites (no server needed):

```yaml
- name: Run SEO audit
  uses: henosch/google-console-seo-geo@v0
  with:
    mode: static
    dir: ./dist
    fail-on: high
```

### GitHub Actions (Manual Binary)

If you prefer downloading the binary directly:

```yaml
name: SEO Audit
on: [pull_request]

jobs:
  seo:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-node@v4
        with:
          node-version: "22"
      - run: npm ci

      - name: Download SEO Crawler SDK
        run: |
          curl -sL https://github.com/henosch/google-console-seo-geo/releases/latest/download/seo-crawler-linux-amd64 -o seo-crawler
          chmod +x seo-crawler

      - name: Run SEO audit
        run: |
          ./seo-crawler \
            --mode=full \
            --start-cmd="npm run dev" \
            --wait-for=http://localhost:3000 \
            --url=http://localhost:3000 \
            --fail-on=high
```

### CLI Flags

| Flag                | Description                                                        | Default            |
| ------------------- | ------------------------------------------------------------------ | ------------------ |
| `--mode`            | `static` or `full`                                                 | —                  |
| `--dir`             | HTML directory (static mode)                                       | —                  |
| `--url`             | Server URL (full mode)                                             | —                  |
| `--fail-on`         | Severity threshold (`critical`, `high`, `medium`, `low`)           | `high`             |
| `--ignore`          | Comma-separated rule keys to skip                                  | —                  |
| `--only`            | Comma-separated rule keys to run                                   | —                  |
| `--start-cmd`       | Commands to start servers (comma-separated for multiple)           | —                  |
| `--wait-for`        | URLs to poll until ready (comma-separated for multiple)            | —                  |
| `--wait-timeout`    | Max wait time per URL (e.g. `30s`, `1m`)                           | `30s`              |
| `--format`          | `text` or `json`                                                   | `text`             |
| `--output`          | Write JSON report to file                                          | —                  |
| `--max-pages`       | Max pages to crawl (0 = unlimited)                                 | `0`                |
| `--port`            | Port to set as `PORT` env var for `--start-cmd` processes          | —                  |
| `--exclude-urls`    | Comma-separated URL patterns to exclude (supports `*` wildcard)    | —                  |
| `--only-urls`       | Comma-separated URL patterns to analyze exclusively (supports `*`) | —                  |
| `--exclude-noindex` | Skip SEO rules on noindex pages                                    | `false`            |
| `--config`          | Path to config file                                                | `.seo-crawler.yml` |

### Exit Codes

| Code | Meaning                                 |
| ---- | --------------------------------------- |
| `0`  | All checks pass                         |
| `1`  | Issues at or above `--fail-on` severity |
| `2`  | Configuration error                     |

## API Reference

| Method | Endpoint                     | Description            |
| ------ | ---------------------------- | ---------------------- |
| `POST` | `/api/crawl`                 | Start a new crawl      |
| `GET`  | `/api/crawl/:id/progress`    | SSE progress stream    |
| `GET`  | `/api/report/:id`            | Full audit report      |
| `GET`  | `/api/report/:id/export/csv` | Export as CSV          |
| `GET`  | `/api/report/:id/export/md`  | Export as Markdown     |
| `GET`  | `/api/rules`                 | List rules and presets |
| `GET`  | `/api/health`                | Health check           |

**Start a crawl:**

```bash
curl -X POST http://localhost:8080/api/crawl \
  -H "Content-Type: application/json" \
  -d '{"domain": "example.com"}'
```

## Development

```bash
make build          # Build backend binary
make build-sdk      # Build SDK CLI
make build-all      # Build both
make dev            # Run backend (dev mode)
make test           # Run all tests
make lint           # Run go vet
make tidy           # Run go mod tidy
make web-dev        # Start frontend dev server
make web-build      # Build frontend for production
make clean          # Remove build artifacts
```

> **Windows:** install Make with `winget install GnuWin32.Make`

## Documentation

When running the app, full documentation is available at `/docs`:

- **Overview** — features and architecture
- **Getting Started** — installation and setup
- **Web UI Guide** — using the web interface
- **CI/CD SDK** — pipeline integration
- **Rules Reference** — all 187 rules with examples and fix instructions
- **Rule Presets** — preset details
- **Localhost Crawling** — testing local development servers
- **API Reference** — REST API endpoints

## Contributing

Contributions are welcome! Please read [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines on:

- Setting up the development environment
- Adding new audit rules
- Code style and conventions
- Pull request process

See the [issue templates](.github/ISSUE_TEMPLATE/) for reporting bugs, requesting features, or proposing new rules.

## Thanks

Many thanks to [booltools-seo-crawler](https://github.com/booltools/booltools-seo-crawler) by MarceloBD (booltools) for the inspiration and the foundation this project grew from: the crawler, the rule engine, the CI/CD SDK and the original report UI. This project builds on it with Google Search Console and Search Central checks, Google-weighted scoring, Core Web Vitals via PageSpeed Insights, Bing & Copilot, ads and analytics rules, and self-hosting behind Caddy or Apache.

## License

MIT License — see the [LICENSE](LICENSE) file.

Copyright © 2026 henosch@github. Original work copyright © 2026 MarceloBD (booltools-seo-crawler).
