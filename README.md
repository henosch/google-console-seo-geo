<p align="center">
  <img src="web/public/screenshots/home.png" alt="Google Console SEO &amp; GEO — start page" width="760" />
</p>

<h1 align="center">Google Console SEO &amp; GEO</h1>

<p align="center">
  <strong>Self-hosted website audit for Google, Search Console, Bing and AI search</strong>
</p>

<p align="center">
  <a href="https://github.com/henosch/google-console-seo-geo/actions/workflows/ci.yml"><img src="https://github.com/henosch/google-console-seo-geo/actions/workflows/ci.yml/badge.svg?branch=master" alt="CI" /></a>
  <a href="https://hub.docker.com/r/monzal/google-console-seo-geo"><img src="https://img.shields.io/docker/v/monzal/google-console-seo-geo?sort=semver&amp;logo=docker&amp;label=docker" alt="Docker" /></a>
  <a href="https://hub.docker.com/r/monzal/google-console-seo-geo"><img src="https://img.shields.io/docker/pulls/monzal/google-console-seo-geo?logo=docker" alt="Docker pulls" /></a>
  <a href="https://github.com/henosch/google-console-seo-geo/releases"><img src="https://img.shields.io/github/v/release/henosch/google-console-seo-geo" alt="Release" /></a>
  <a href="https://github.com/henosch/google-console-seo-geo/blob/master/LICENSE"><img src="https://img.shields.io/github/license/henosch/google-console-seo-geo" alt="License" /></a>
  <img src="https://img.shields.io/badge/Go-1.26-00ADD8?logo=go" alt="Go" />
  <img src="https://img.shields.io/badge/Astro-6-BC52EE?logo=astro" alt="Astro" />
</p>

<p align="center">
  <a href="https://henosch.github.io/google-console-seo-geo/">Website</a> •
  <a href="#quick-start">Quick Start</a> •
  <a href="#configuration">Configuration</a> •
  <a href="#features">Features</a> •
  <a href="#screenshots">Screenshots</a> •
  <a href="#cicd-cli">CI/CD</a> •
  <a href="CHANGELOG.md">Changelog</a>
</p>

---

Analyze any website with **187 checks in 19 categories**: Google Search Central requirements, the problems **Google Search Console** reports, **Core Web Vitals** from PageSpeed Insights, Bing & Copilot, technical and on-page SEO, structured data, security, ads and analytics, and **generative engine optimization (GEO)** for AI search. Every finding says whether it comes from Google, Bing or is an SEO rule of thumb, and how to fix it.

Everything runs in **one Docker image** (`linux/amd64`, `linux/arm64`): the container is its own web server, with HTTPS via Let's Encrypt built in. No Apache, Caddy or nginx needed — but it works behind them too.

## Quick Start

```bash
docker run -d --name google-console-seo-geo -p 9911:9911 \
  -v seo-geo-data:/app/data --restart unless-stopped \
  monzal/google-console-seo-geo
```

Open **http://localhost:9911** and enter a domain.

### With Docker Compose

```bash
git clone https://github.com/henosch/google-console-seo-geo.git
cd google-console-seo-geo
cp config/default.env config/custom.env    # your settings (git-ignored)
ln -s config/custom.env .env               # compose reads the ports from it
docker compose up -d
```

Or let the installer ask the questions and write `config/custom.env`:

```bash
./install.sh             # interactive (English/German, follows LANG)
./install.sh --dry-run   # only write the generated files to ./install-out/
```

It sets up the container alone (plain HTTP, HTTPS with Let's Encrypt, or an existing certbot certificate) or behind Caddy or Apache that already run on the host (one proxy rule, access protection with login and/or IP ranges). All answers can be preset with `SEO_*` variables, listed in the header of `install.sh`.

### Update

```bash
docker compose pull && docker compose up -d
```

Reports are kept in the data volume. Every release is a Docker tag (`monzal/google-console-seo-geo:1.0.1`); `latest` follows the newest release. See the [changelog](CHANGELOG.md); the running version is shown in the footer and in `/api/health`.

## Configuration

All settings live in [`config/default.env`](config/default.env), with an explanation for each. Copy it to `config/custom.env` and change only what you need — `custom.env` wins over the defaults and over `docker run -e`. Changes need a restart, never a rebuild.

| Setting | Default | Meaning |
| ------- | ------- | ------- |
| `PUBLIC_PORT` | `9911` | Host port of the app (443 with HTTPS, 80 without) |
| `PUBLIC_HTTP_PORT` | `9980` | Host port for HTTP → HTTPS redirect (80 for public HTTPS) |
| `BIND_ADDRESS` | `0.0.0.0` | `127.0.0.1` = only reachable from the host |
| `BASE_PATH` | `/` | Serve under a subpath, e.g. `/seo` |
| `SITE_URL` | — | Public URL for canonical / Open Graph links |
| `ACME_DOMAINS`, `ACME_EMAIL` | — | HTTPS with automatic Let's Encrypt certificates |
| `LETSENCRYPT_DOMAIN`, `LETSENCRYPT_DIR` | — | HTTPS with an existing certbot certificate |
| `TLS_CERT_FILE`, `TLS_KEY_FILE` | — | HTTPS with any other certificate |
| `TRUST_PROXY` | `false` | `true` only behind a reverse proxy that sets `X-Forwarded-For` |
| `CRAWL_WORKERS` | `3` | Audits running at the same time |
| `API_RATE_LIMIT` | `30` | API requests per minute and client IP |
| `PAGESPEED_API_KEY` | — | Enables Core Web Vitals (PageSpeed Insights) |
| `PAGESPEED_EXTERNAL_DAILY_LIMIT` | `3` | PageSpeed audits per day for outside clients |
| `PAGESPEED_UNLIMITED_CIDRS`, `PAGESPEED_UNLIMITED_HOSTS` | — | Clients without limit (LAN is always unlimited) |

### `custom.env` with plain `docker run`

The file is optional and never created for you. Create it first, then mount it:

```bash
docker run -d --name google-console-seo-geo -p 9911:9911 \
  -v seo-geo-data:/app/data \
  -v "$PWD/custom.env:/app/config/custom.env:ro" \
  --restart unless-stopped \
  monzal/google-console-seo-geo
```

`custom.env` must exist before the first start, otherwise Docker creates an empty directory in its place.

Or put it into the data volume of a running container, without a second mount:

```bash
docker cp custom.env google-console-seo-geo:/app/data/custom.env
docker restart google-console-seo-geo
```

The container uses the first file it finds: `$CUSTOM_ENV_FILE`, `/app/config/custom.env`, `/app/data/custom.env`.

`PUBLIC_PORT`, `PUBLIC_HTTP_PORT`, `BIND_ADDRESS` and `LETSENCRYPT_DIR` only work with Docker Compose. With `docker run`, publish ports with `-p` (e.g. `-p 80:9911`, or `-p 127.0.0.1:9911:9911` for host-only access) and mount certificates with `-v /etc/letsencrypt:/etc/letsencrypt:ro`.

### Typical setups

**LAN, no port in the URL**

```env
PUBLIC_PORT=80
```

**Own domain with HTTPS** (ports 80 and 443 free on the host, DNS pointing to it)

```env
PUBLIC_PORT=443
PUBLIC_HTTP_PORT=80
ACME_DOMAINS=seo.example.com
ACME_EMAIL=you@example.com
SITE_URL=https://seo.example.com
```

**Existing certbot certificate**

```env
PUBLIC_PORT=443
PUBLIC_HTTP_PORT=80
LETSENCRYPT_DOMAIN=seo.example.com
LETSENCRYPT_DIR=/etc/letsencrypt
```

**Behind an existing web server** (Apache, Caddy, nginx keep ports 80/443)

```env
BIND_ADDRESS=127.0.0.1
BASE_PATH=/seo
TRUST_PROXY=true
```

```apache
ProxyPass        /seo/ http://127.0.0.1:9911/seo/ flushpackets=on
ProxyPassReverse /seo/ http://127.0.0.1:9911/seo/
```

```caddy
handle /seo/* {
    reverse_proxy 127.0.0.1:9911 {
        flush_interval -1
    }
}
```

The progress stream uses Server-Sent Events: the proxy must not buffer it (`flushpackets=on`, `flush_interval -1`, nginx `proxy_buffering off`).

> The app has no login of its own. If it is reachable from the internet, protect it (firewall, VPN, or login/IP rules in your proxy — `install.sh` can set them up).

### PageSpeed Insights (optional)

Set a free API key from the Google Cloud console ("PageSpeed Insights API") as `PAGESPEED_API_KEY` in `config/custom.env`. The report then shows LCP, INP and CLS (real-user data from the Chrome UX Report when available) and whether an audit was measured. Never commit `custom.env`.

## Features

- **187 audit rules** across 19 categories, each marked by its basis: **Google** (80), **Bing** (4), **SEO rule of thumb** (61) or **GEO / AI** (42)
- **Search Console issues** — 28 rules find what Google Search Console reports (page indexing: 404, soft 404, noindex, blocked by robots.txt, redirects, duplicates without canonical; sitemaps; HTTPS; Core Web Vitals; rich results) before Google lists it, with the fix for each. No Search Console access needed
- **Google-weighted SEO score** — every distinct Google issue costs fixed points by severity, Search Console issues 1.5x; rules of thumb weigh less. A site with a dozen Google problems cannot score an A
- **Core Web Vitals** — optional [PageSpeed Insights](https://developers.google.com/speed/docs/insights/v5/get-started) integration: LCP, INP, CLS (real-user data from the Chrome UX Report when available, Lighthouse lab values otherwise) plus mobile tap targets, with a per-day budget for outside visitors
- **Bing & Copilot** — sitemap discovery and lastmod, noarchive/nocache, Bing Webmaster Tools verification
- **GEO and Agent Readiness** — AI crawler access, llms.txt, citability, entity authority, agent discovery files; separate scores
- **Ads & Analytics** — ads.txt, AdSense consent (CMP), consent mode v2, legacy Universal Analytics; scored only on sites that use ads or tracking
- **Practical report** — category sidebar, sticky filter bar with text search (`/`), one click for *Google only*, *Search Console* or a severity (filters combine), expand/collapse all, CSV / AI fix list / PDF at the top
- **Dark design** by default, light theme switchable in the header
- **Recent audits** on the start page (stored only in your browser); quick presets right below the domain field
- **Real-time progress** — live issues via Server-Sent Events, plus a countdown for the site analysis phase
- **Rule presets** — Search Console, Google only, Full Scan, Essential, Blog, E-Commerce, Video, Landing Page, Technical, GEO, Bing, Analytics, AdSense
- **Export** as CSV or Markdown (AI-agent-friendly); all findings are selected, narrow it to Google or Search Console with one click
- **Fix snippets** — e.g. the Apache/nginx redirect for `/index.html` duplicates
- **Ad-blocker aware** — links behind bot challenges (Cloudflare, captcha) and hosts blocked by a DNS ad blocker on the crawler's network are not reported as broken
- **CI/CD SDK** — standalone CLI binary for deployment pipelines
- **Localhost crawling** — test your dev server before deploying
- **One Docker image** — its own web server with built-in HTTPS (Let's Encrypt), runs alone or behind Caddy, Apache or nginx, subpath hosting (e.g. `/seo`)

## Screenshots

### Audit report

<p align="center">
  <img src="web/public/screenshots/report.png" alt="Audit report" width="760" />
</p>

### Light theme

Switch with the sun/moon button in the header.

<p align="center">
  <img src="web/public/screenshots/home-light.png" alt="Start page in the light theme" width="760" />
</p>

<p align="center">
  <img src="web/public/screenshots/report-light.png" alt="Audit report in the light theme" width="760" />
</p>

### Documentation

<p align="center">
  <img src="web/public/screenshots/docs.png" alt="Documentation" width="760" />
</p>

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

## CI/CD CLI

Catch SEO regressions in your deployment pipeline with the standalone CLI. Binaries for Linux, macOS and Windows are attached to every [release](https://github.com/henosch/google-console-seo-geo/releases).

The CLI is a separate program. You don't need it for the web app, and it is not part of the Docker image.

### Install

```bash
# Linux x86-64: seo-crawler-linux-amd64, ARM / Raspberry Pi (64-bit): seo-crawler-linux-arm64
curl -fL https://github.com/henosch/google-console-seo-geo/releases/latest/download/seo-crawler-linux-amd64 -o seo-crawler
chmod +x seo-crawler
sudo mv seo-crawler /usr/local/bin/
seo-crawler --help
```

Other platforms: `seo-crawler-darwin-arm64` (Apple Silicon), `seo-crawler-darwin-amd64` (Intel Mac), `seo-crawler-windows-amd64.exe`. With GitHub Actions no install is needed, see [below](#github-actions).

### Usage

```bash
# Scan a website (replace example.com with your own site)
seo-crawler --mode=full --url=https://example.com --max-pages=20

# Start your project's dev server, scan it, then stop it
# (port 3000 is an example, use the port of your dev server)
seo-crawler \
  --mode=full \
  --start-cmd="npm run dev" \
  --wait-for=http://localhost:3000 \
  --url=http://localhost:3000 \
  --fail-on=high

# Scan static HTML files
seo-crawler --mode=static --dir=./dist
```

### Configuration file

Instead of typing the options every time, put them into a file named `.seo-crawler.yml` in the root folder of **your** project. Then run `seo-crawler` there without any options. Options on the command line win over the file.

**Example 1: folder with finished HTML files** (no server needed)

```yaml
# .seo-crawler.yml
mode: static
dir: ./dist          # folder with your built HTML files
fail_on: high
```

**Example 2: website that is already online**

```yaml
# .seo-crawler.yml
mode: full
url: https://example.com
max_pages: 50        # 0 = no limit
fail_on: high
ignore:              # rules to skip
  - bing_webmaster_verification
exclude_urls:        # pages to skip
  - /admin/*
output: seo-report.json   # also write a JSON report
```

**Example 3: project with one dev server**

```yaml
# .seo-crawler.yml
mode: full
url: http://localhost:3000        # the address your dev server prints
start_cmd: "npm run dev"          # how you start it
wait_for: http://localhost:3000   # scan starts when this address answers
wait_timeout: 60s
fail_on: high
```

### Multiple Servers

For projects where the website needs a second server, for example an API. Assume this layout:

```text
my-project/
├── .seo-crawler.yml
├── backend/     started with "npm start",   runs on port 8080
└── frontend/    started with "npm run dev", runs on port 3000
```

```yaml
# .seo-crawler.yml
mode: full
url: http://localhost:3000              # the website to scan (frontend)
start_cmd:                              # both are started, in this order
  - "cd backend && npm start"
  - "cd frontend && npm run dev"
wait_for:                               # the scan starts when both answer
  - http://localhost:8080/health        # any backend URL that answers
  - http://localhost:3000
wait_timeout: 90s
fail_on: high
```

```bash
cd my-project
seo-crawler
```

The same without a file, commands and URLs separated by commas:

```bash
seo-crawler --mode=full --url=http://localhost:3000 \
  --start-cmd="cd backend && npm start,cd frontend && npm run dev" \
  --wait-for="http://localhost:8080/health,http://localhost:3000" \
  --wait-timeout=90s
```

The servers are stopped automatically after the scan.

### GitHub Actions

GitHub can run the audit automatically. Create the file `.github/workflows/seo.yml` in **your** repository with one of these examples, commit and push it. The result is in the **Actions** tab of the repository; the job turns red when issues at or above `fail-on` are found.

**Example 1: check your live website every Monday**

No project code needed, only change the URL.

```yaml
name: SEO Audit
on:
  schedule:
    - cron: "0 6 * * 1"   # Mondays, 06:00 UTC
  workflow_dispatch:      # adds a "Run workflow" button

jobs:
  seo:
    runs-on: ubuntu-latest
    steps:
      - uses: henosch/google-console-seo-geo@v1
        with:
          mode: full
          url: https://example.com
          max-pages: "50"
          fail-on: high
```

**Example 2: static site, check every pull request**

For Astro, Vite, Hugo and others that build HTML files into a folder. Plain HTML in the repository: remove the Node.js and `npm` steps and set `dir` to your folder.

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
      - run: npm run build

      - uses: henosch/google-console-seo-geo@v1
        with:
          mode: static
          dir: ./dist        # the folder your build writes to
          fail-on: high
```

**Example 3: frontend and backend, with a report to download**

Start the servers in their own steps (the `&` keeps them running), then scan. Uses the layout from [Multiple Servers](#multiple-servers); with only one server, remove the backend step and its `curl` line. For a single server the action can also start it itself: `start-cmd: "npm run dev"` and `wait-for: http://localhost:3000`.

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

      - name: Start backend
        working-directory: backend
        run: |
          npm ci
          npm start &

      - name: Start frontend
        working-directory: frontend
        run: |
          npm ci
          npm run dev &

      - name: Wait until both answer
        run: |
          timeout 90 bash -c 'until curl -fs http://localhost:8080/health >/dev/null; do sleep 1; done'
          timeout 90 bash -c 'until curl -fs http://localhost:3000 >/dev/null; do sleep 1; done'

      - uses: henosch/google-console-seo-geo@v1
        with:
          mode: full
          url: http://localhost:3000
          fail-on: high
          output: seo-report.json

      - name: Upload report
        if: always()         # also when the audit failed
        uses: actions/upload-artifact@v4
        with:
          name: seo-report
          path: seo-report.json
```

### CLI Flags

| Flag                | Description                                                        | Default            |
| ------------------- | ------------------------------------------------------------------ | ------------------ |
| `--mode`            | `static` or `full`                                                 | —                  |
| `--dir`             | HTML directory (static mode)                                       | —                  |
| `--url`             | Server URL (full mode)                                             | —                  |
| `--fail-on`         | Severity threshold (`critical`, `high`, `medium`, `low`, `info`)   | `high`             |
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
| `--url-mapper`      | Comma-separated URL mappings as `from=to` pairs                    | —                  |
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
| `POST` | `/api/crawl`                 | Start a new audit      |
| `GET`  | `/api/crawl/:id/progress`    | SSE progress stream    |
| `GET`  | `/api/report/:id`            | Full audit report      |
| `GET`  | `/api/report/:id/export/csv` | Export as CSV          |
| `GET`  | `/api/report/:id/export/md`  | Export as Markdown     |
| `GET`  | `/api/rules`                 | List rules and presets |
| `GET`  | `/api/health`                | Health check and version |

Under a subpath the API is at `<BASE_PATH>/api/...`.

An audit runs in the background. `POST /api/crawl` returns at once with the job (`"status":"queued"`, counters still `0`, `maxPages: 0` = no limit); the results come from `/api/report/<id>` when the status is `completed`:

```bash
# 1. start the audit and keep its id
ID=$(curl -s -X POST http://localhost:9911/api/crawl \
  -H "Content-Type: application/json" \
  -d '{"domain": "example.com"}' | jq -r .id)

# 2. wait until it is done (or follow /api/crawl/$ID/progress, a live SSE stream)
until curl -s http://localhost:9911/api/report/$ID | jq -e '.job.status == "completed" or .job.status == "failed"' >/dev/null; do sleep 5; done

# 3. scores and findings
curl -s http://localhost:9911/api/report/$ID | jq '{status: .job.status, pages: .job.pagesCrawled, seo: .seoScore.overall, geo: .geoScore.overall, bySeverity: .issuesBySeverity}'
curl -s http://localhost:9911/api/report/$ID/export/md -o report.md
```

## Documentation

The app includes its documentation at `/docs` (also on the [website](https://henosch.github.io/google-console-seo-geo/)): getting started, web UI guide, CI/CD CLI, all 187 rules with examples and fixes, rule presets, localhost crawling and the API.

## Contributing

Issues and pull requests are welcome — see [CONTRIBUTING.md](CONTRIBUTING.md) and the [issue templates](.github/ISSUE_TEMPLATE/).

## License

MIT License — see [LICENSE](LICENSE).
