#!/usr/bin/env bash
# install.sh - install booltools-seo-crawler (Docker) behind Caddy or Apache.
#
#   ./install.sh             interactive install
#   ./install.sh --dry-run   ask the same questions, but only write the generated
#                            files to ./install-out/ (no docker, no sudo, no system changes)
#   ./install.sh --yes       take every preset/default without asking (see SEO_* below)
#
# What it does
#   1. asks which reverse proxy you use (Caddy / Apache / none)
#   2. asks for domain, public path (/ or e.g. /seo), access protection
#   3. writes docker-compose.override.yml (BASE_PATH / SITE_URL build args)
#   4. optional: writes seo-crawler.env with a PageSpeed Insights API key
#      (Core Web Vitals; git-ignored, mode 600)
#   5. builds + starts the container (ports bound to 127.0.0.1 only)
#   6. writes the proxy config, validates it, backs up what it changes, reloads the proxy
#
# Presets: every answer can be preset with an environment variable, it then becomes
# the default of the question (or the answer, with --yes). Keep your real values in
# a git-ignored wrapper script, e.g. install.local.sh, that exports them and runs
# this script. Variables:
#   SEO_PROXY=caddy|apache|none   SEO_DOMAIN   SEO_BASE_PATH   SEO_PUBLIC_PORT
#   SEO_AUTH=y|n   SEO_AUTH_USER   SEO_ALLOW_IPS="cidr cidr"   SEO_HTPASSWD_FILE
#   SEO_SET_PASSWORD=y|n           (Apache: (re)set the password of an existing user)
#   SEO_REBUILD=y|n                (build and start the container)
#   SEO_CADDYFILE                  (default /etc/caddy/Caddyfile)
#   SEO_APACHE_VHOST               (existing SSL vhost file for a subpath)
#   SEO_APACHE_CONF                (snippet path, default conf-available/booltools-seo-crawler.conf)
#   SEO_APACHE_DEFINE              (guard name, default BOOLTOOLS_SEO_CRAWLER)
#   SEO_APACHE_ACCESS_FILE         (file with your own Require/Auth lines, replaces the generated ones)
#   SEO_APACHE_CSP=y|n             (app specific Content-Security-Policy, allows Google Fonts)
#   SEO_APACHE_MODSEC_FIX=y|n      (disable ModSecurity rule 200002 for the API only)
#   SEO_PAGESPEED=y|n              (configure PageSpeed Insights / Core Web Vitals)
#   SEO_PAGESPEED_KEEP=y|n         (keep an existing seo-crawler.env, default y)
#   SEO_PAGESPEED_API_KEY          (only for --yes; otherwise the key is asked hidden)
#   SEO_PAGESPEED_LIMIT            (PageSpeed crawls per day for outside clients, default 3)
#   SEO_PAGESPEED_UNLIMITED_CIDRS  (extra unlimited ranges; LAN/private ranges always are)
#   SEO_PAGESPEED_UNLIMITED_HOSTS  (host names whose IPs are unlimited, e.g. your DynDNS name)
#
# Passwords are never read by this script: htpasswd / caddy hash-password prompt you directly.
# The PageSpeed key is read without echo and only written to seo-crawler.env, never printed.
set -euo pipefail

# apache2ctl, a2enmod etc. live in sbin, which is often not in a normal user's PATH
PATH="$PATH:/usr/local/sbin:/usr/sbin:/sbin"
export PATH

REPO_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$REPO_DIR"

DRY_RUN=0
ASSUME_YES=0
OUT_DIR="$REPO_DIR/install-out"
API_PORT=8080
UI_PORT=14321 # host port of the UI, see docker-compose.yml (127.0.0.1:14321 -> container 4321)

for arg in "$@"; do
  case "$arg" in
    --dry-run) DRY_RUN=1 ;;
    -y | --yes) ASSUME_YES=1 ;;
    -h | --help)
      sed -n '2,/^set -euo/p' "$0" | sed '$d' | sed 's/^# \{0,1\}//'
      exit 0
      ;;
    *)
      echo "Unknown option: $arg (use --dry-run, --yes or --help)" >&2
      exit 2
      ;;
  esac
done

# ---------------------------------------------------------------- helpers
case "${LC_ALL:-${LANG:-}}" in de*) L=de ;; *) L=en ;; esac
t() { if [ "$L" = de ]; then printf '%s' "$2"; else printf '%s' "$1"; fi; }
say() { printf '%s\n' "$(t "$1" "$2")"; }
warn() { printf '!! %s\n' "$(t "$1" "$2")" >&2; }
die() {
  printf 'ERROR: %s\n' "$(t "$1" "$2")" >&2
  exit 1
}

ask() { # ask VAR "en" "de" [default]
  local var=$1 prompt reply="" def=${4:-}
  prompt="$(t "$2" "$3")"
  if [ "$ASSUME_YES" = 1 ] && [ -n "$def" ]; then
    printf '%s: %s\n' "$prompt" "$def"
    printf -v "$var" '%s' "$def"
    return 0
  fi
  if [ -n "$def" ]; then
    read -r -p "$prompt [$def]: " reply || true
    reply=${reply:-$def}
  else
    read -r -p "$prompt: " reply || true
  fi
  printf -v "$var" '%s' "$reply"
}

ask_optional() { # ask_optional VAR "en" "de" [default]: like ask, but --yes also takes an empty default
  if [ "$ASSUME_YES" = 1 ]; then
    printf '%s: %s\n' "$(t "$2" "$3")" "${4:-}"
    printf -v "$1" '%s' "${4:-}"
    return 0
  fi
  ask "$@"
}

ask_required() { # ask_required VAR "en" "de" [default]
  local var=$1
  while :; do
    ask "$@"
    [ -n "${!var}" ] && return 0
    [ "$ASSUME_YES" = 1 ] && die "--yes: no preset for a required value ($var)." "--yes: keine Vorgabe für einen Pflichtwert ($var)."
    warn "A value is required." "Eine Eingabe ist erforderlich."
  done
}

yesno() { # yesno "en" "de" default(y|n)  -> exit 0 if yes
  local def=${3:-n} reply="" hint="[y/N]"
  case "$def" in y | Y | j | J | yes | ja) def=y ;; *) def=n ;; esac
  [ "$def" = y ] && hint="[Y/n]"
  if [ "$ASSUME_YES" = 1 ]; then
    printf '%s %s\n' "$(t "$1" "$2")" "$def"
    [ "$def" = y ]
    return
  fi
  read -r -p "$(t "$1" "$2") $hint " reply || true
  reply=${reply:-$def}
  case "$reply" in y | Y | j | J | yes | ja | Yes | Ja) return 0 ;; *) return 1 ;; esac
}

valid_domain() { [[ $1 =~ ^[A-Za-z0-9]([A-Za-z0-9.-]*[A-Za-z0-9])?$ ]] && [[ $1 == *.* || $1 == localhost ]]; }
valid_port() { [[ $1 =~ ^[0-9]+$ ]] && [ "$1" -ge 1 ] && [ "$1" -le 65535 ]; }

normalize_path() { # "seo" -> "/seo", "/seo/" -> "/seo", "" or "/" -> "/"
  local p=${1:-/}
  [ -z "$p" ] && p=/
  [[ $p == /* ]] || p="/$p"
  while [ "${#p}" -gt 1 ] && [[ $p == */ ]]; do p=${p%/}; done
  printf '%s' "$p"
}
valid_path() { [[ $1 == / ]] || [[ $1 =~ ^/[A-Za-z0-9._-]+(/[A-Za-z0-9._-]+)*$ ]]; }

SUDO=""
if [ "$(id -u)" -ne 0 ]; then SUDO="sudo"; fi

run_root() { # run as root (sudo), or only print it in dry-run mode
  if [ "$DRY_RUN" = 1 ]; then
    printf '[dry-run] %s %s\n' "${SUDO:-}" "$*"
  else
    $SUDO "$@"
  fi
}

put_file() { # put_file SRC DEST [mode]: install a generated file (dry-run: under install-out/)
  local src=$1 dest=$2 mode=${3:-644}
  if [ "$DRY_RUN" = 1 ]; then
    mkdir -p "$OUT_DIR$(dirname "$dest")"
    cp "$src" "$OUT_DIR$dest"
    say "[dry-run] wrote $OUT_DIR$dest" "[dry-run] geschrieben: $OUT_DIR$dest"
  else
    $SUDO install -D -m "$mode" "$src" "$dest"
  fi
}

backup_file() { # backup_file FILE -> prints backup path (empty if file does not exist)
  local f=$1 b
  b="/root/booltools-seo-backup-$(date +%Y%m%d-%H%M%S)"
  if [ "$DRY_RUN" = 1 ]; then return 0; fi
  if $SUDO test -e "$f"; then
    $SUDO mkdir -p "$b"
    $SUDO cp -a "$f" "$b/"
    printf '%s/%s' "$b" "$(basename "$f")"
  fi
}

TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

# ---------------------------------------------------------------- questions
say "booltools-seo-crawler installer" "booltools-seo-crawler Installation"
[ "$DRY_RUN" = 1 ] && say "DRY RUN: files go to $OUT_DIR, nothing on the system is changed." \
  "DRY RUN: Dateien landen in $OUT_DIR, am System wird nichts geändert."
echo
say "Which web server should publish the app?" "Welcher Webserver soll die App veröffentlichen?"
echo "  1) Caddy"
echo "  2) Apache"
say "  3) none (only start the container on 127.0.0.1)" "  3) keiner (Container nur auf 127.0.0.1 starten)"
PROXY="" PROXY_DEFAULT=""
case "${SEO_PROXY:-}" in
  1 | caddy | Caddy) PROXY_DEFAULT=1 ;;
  2 | apache | Apache) PROXY_DEFAULT=2 ;;
  3 | none) PROXY_DEFAULT=3 ;;
  "") ;;
  *) die "SEO_PROXY must be caddy, apache or none." "SEO_PROXY muss caddy, apache oder none sein." ;;
esac
while :; do
  ask PROXY "Choice" "Auswahl" "$PROXY_DEFAULT"
  case "$PROXY" in 1 | 2 | 3) break ;; *) warn "Enter 1, 2 or 3." "Bitte 1, 2 oder 3 eingeben." ;; esac
done

DOMAIN=""
BASE_PATH="/"
PUBLIC_PORT=443
if [ "$PROXY" != 3 ]; then
  while :; do
    ask_required DOMAIN "Domain (host name, e.g. seo.example.com)" "Domain (Hostname, z.B. seo.example.com)" "${SEO_DOMAIN:-}"
    valid_domain "$DOMAIN" && break
    [ "$ASSUME_YES" = 1 ] && die "Invalid SEO_DOMAIN: $DOMAIN" "Ungültige SEO_DOMAIN: $DOMAIN"
    warn "Not a valid host name." "Kein gültiger Hostname."
  done
  while :; do
    ask BASE_PATH "Public path ('/' = whole domain, '/seo' = under a subpath)" \
      "Öffentlicher Pfad ('/' = ganze Domain, '/seo' = unter einem Unterpfad)" "${SEO_BASE_PATH:-/}"
    BASE_PATH="$(normalize_path "$BASE_PATH")"
    valid_path "$BASE_PATH" && break
    [ "$ASSUME_YES" = 1 ] && die "Invalid SEO_BASE_PATH: $BASE_PATH" "Ungültiger SEO_BASE_PATH: $BASE_PATH"
    warn "Invalid path." "Ungültiger Pfad."
  done
  while :; do
    ask PUBLIC_PORT "Public HTTPS port" "Öffentlicher HTTPS-Port" "${SEO_PUBLIC_PORT:-443}"
    valid_port "$PUBLIC_PORT" && break
    [ "$ASSUME_YES" = 1 ] && die "Invalid SEO_PUBLIC_PORT: $PUBLIC_PORT" "Ungültiger SEO_PUBLIC_PORT: $PUBLIC_PORT"
    warn "Invalid port." "Ungültiger Port."
  done
fi

SITE_URL=""
if [ -n "$DOMAIN" ]; then
  SITE_URL="https://$DOMAIN"
  [ "$PUBLIC_PORT" != 443 ] && SITE_URL="$SITE_URL:$PUBLIC_PORT"
fi

# access protection (Caddy and Apache)
USE_AUTH=0 AUTH_USER="" HTPASSWD_FILE="" ALLOW_IPS="" ACCESS_FILE=""
if [ "$PROXY" = 2 ] && [ -n "${SEO_APACHE_ACCESS_FILE:-}" ]; then
  [ -r "$SEO_APACHE_ACCESS_FILE" ] || die "SEO_APACHE_ACCESS_FILE not readable: $SEO_APACHE_ACCESS_FILE" \
    "SEO_APACHE_ACCESS_FILE nicht lesbar: $SEO_APACHE_ACCESS_FILE"
  ACCESS_FILE=$SEO_APACHE_ACCESS_FILE
fi
if [ "$PROXY" != 3 ]; then
  echo
  say "The crawler fetches arbitrary URLs and has no login of its own. Protect it." \
    "Der Crawler ruft beliebige URLs ab und hat keinen eigenen Login. Bitte schützen."
  [ -n "$ACCESS_FILE" ] && say "Access rules come from $ACCESS_FILE; the login answers only manage the password file." \
    "Zugriffsregeln kommen aus $ACCESS_FILE; die Login-Antworten verwalten nur die Passwortdatei."
  if yesno "Require a login (Basic Auth)?" "Login verlangen (Basic Auth)?" "${SEO_AUTH:-y}"; then
    USE_AUTH=1
    ask_required AUTH_USER "Login user name" "Benutzername für den Login" "${SEO_AUTH_USER:-admin}"
  fi
  if [ -z "$ACCESS_FILE" ]; then
    local_ips_default=n
    [ -n "${SEO_ALLOW_IPS:-}" ] && local_ips_default=y
    if yesno "Allow an IP range without login / restrict to it (e.g. 192.168.1.0/24)?" \
      "Einen IP-Bereich ohne Login erlauben / darauf beschränken (z.B. 192.168.1.0/24)?" "$local_ips_default"; then
      ask_required ALLOW_IPS "CIDR ranges, space separated" "CIDR-Bereiche, durch Leerzeichen getrennt" "${SEO_ALLOW_IPS:-}"
    fi
  fi
  if [ "$USE_AUTH" = 0 ] && [ -z "$ALLOW_IPS" ] && [ -z "$ACCESS_FILE" ]; then
    warn "No protection selected: anyone can use the crawler through your server." \
      "Kein Schutz gewählt: Jeder kann den Crawler über deinen Server benutzen."
    yesno "Continue without protection?" "Ohne Schutz fortfahren?" n || die "Aborted." "Abgebrochen."
  fi
fi

# ---------------------------------------------------------------- docker
echo
say "== Step 1: docker-compose.override.yml" "== Schritt 1: docker-compose.override.yml"
OVERRIDE="$REPO_DIR/docker-compose.override.yml"
[ "$DRY_RUN" = 1 ] && OVERRIDE="$TMP/docker-compose.override.yml"
WRITE_OVERRIDE=1
if [ -e "$REPO_DIR/docker-compose.override.yml" ] && [ "$DRY_RUN" = 0 ]; then
  if grep -qE "^[[:space:]]*BASE_PATH:[[:space:]]*\"?$BASE_PATH\"?[[:space:]]*$" "$REPO_DIR/docker-compose.override.yml" &&
    grep -qE "^[[:space:]]*SITE_URL:[[:space:]]*\"?$SITE_URL\"?[[:space:]]*$" "$REPO_DIR/docker-compose.override.yml"; then
    say "docker-compose.override.yml already has these values, keeping it." \
      "docker-compose.override.yml hat diese Werte schon, bleibt unverändert."
    WRITE_OVERRIDE=0
  else
    yesno "docker-compose.override.yml exists with other values. Overwrite?" \
      "docker-compose.override.yml existiert mit anderen Werten. Überschreiben?" y || WRITE_OVERRIDE=0
  fi
fi
if [ "$WRITE_OVERRIDE" = 1 ]; then
  {
    echo "# Generated by install.sh (git-ignored; contains your domain)"
    echo "services:"
    echo "  app:"
    echo "    build:"
    echo "      args:"
    echo "        BASE_PATH: $BASE_PATH"
    echo "        SITE_URL: \"$SITE_URL\""
  } >"$OVERRIDE"
  if [ "$DRY_RUN" = 1 ]; then
    mkdir -p "$OUT_DIR"
    cp "$OVERRIDE" "$OUT_DIR/docker-compose.override.yml"
    say "[dry-run] wrote $OUT_DIR/docker-compose.override.yml" "[dry-run] geschrieben: $OUT_DIR/docker-compose.override.yml"
  else
    say "wrote $OVERRIDE" "geschrieben: $OVERRIDE"
  fi
elif ! grep -qE "BASE_PATH:[[:space:]]*\"?$BASE_PATH\"?[[:space:]]*$" "$REPO_DIR/docker-compose.override.yml"; then
  warn "Kept the existing override. Make sure it sets BASE_PATH=$BASE_PATH." \
    "Bestehende Override-Datei behalten. Sie muss BASE_PATH=$BASE_PATH setzen."
fi

# ---------------------------------------------------------------- PageSpeed
echo
say "== Step 1b: PageSpeed Insights (Core Web Vitals, optional)" "== Schritt 1b: PageSpeed Insights (Core Web Vitals, optional)"
say "With a free Google API key the report shows LCP, INP and CLS of the homepage." \
  "Mit einem kostenlosen Google-API-Key zeigt der Report LCP, INP und CLS der Startseite."
ENV_FILE="$REPO_DIR/seo-crawler.env"
WRITE_ENV=1
if [ -e "$ENV_FILE" ] && [ "$DRY_RUN" = 0 ]; then
  if grep -qE '^PAGESPEED_API_KEY=.+' "$ENV_FILE"; then
    key_state="$(t 'a PageSpeed key is set' 'ein PageSpeed-Key ist gesetzt')"
  else
    key_state="$(t 'no PageSpeed key' 'kein PageSpeed-Key')"
  fi
  if yesno "seo-crawler.env exists ($key_state). Keep it?" "seo-crawler.env existiert ($key_state). Behalten?" "${SEO_PAGESPEED_KEEP:-y}"; then
    WRITE_ENV=0
  fi
fi
if [ "$WRITE_ENV" = 1 ]; then
  pagespeed_default=n
  [ -n "${SEO_PAGESPEED_API_KEY:-}" ] && pagespeed_default=y
  if yesno "Use PageSpeed Insights (needs an API key from console.cloud.google.com)?" \
    "PageSpeed Insights nutzen (braucht einen API-Key von console.cloud.google.com)?" "${SEO_PAGESPEED:-$pagespeed_default}"; then
    PAGESPEED_KEY="${SEO_PAGESPEED_API_KEY:-}"
    while [ -z "$PAGESPEED_KEY" ]; do
      [ "$ASSUME_YES" = 1 ] && die "--yes: SEO_PAGESPEED_API_KEY is not set." "--yes: SEO_PAGESPEED_API_KEY ist nicht gesetzt."
      read -r -s -p "$(t 'API key (input hidden)' 'API-Key (Eingabe unsichtbar)'): " PAGESPEED_KEY || true
      echo
    done
    [[ $PAGESPEED_KEY =~ ^[A-Za-z0-9_-]{20,}$ ]] || warn "The key looks unusual; check it if the Core Web Vitals stay empty." \
      "Der Key sieht ungewöhnlich aus; prüfen, falls die Core Web Vitals leer bleiben."
    say "Outside clients share a daily PageSpeed budget; LAN and private networks are always unlimited." \
      "Externe Clients teilen sich ein Tageskontingent; LAN und private Netze sind immer unbegrenzt."
    while :; do
      ask_optional PAGESPEED_LIMIT "PageSpeed crawls per day for outside clients (empty = unlimited)" \
        "PageSpeed-Crawls pro Tag für externe Clients (leer = unbegrenzt)" "${SEO_PAGESPEED_LIMIT-3}"
      [[ -z $PAGESPEED_LIMIT || $PAGESPEED_LIMIT =~ ^[0-9]+$ ]] && break
      [ "$ASSUME_YES" = 1 ] && die "Invalid SEO_PAGESPEED_LIMIT." "Ungültiges SEO_PAGESPEED_LIMIT."
      warn "Enter a number." "Bitte eine Zahl eingeben."
    done
    PAGESPEED_CIDRS="${SEO_PAGESPEED_UNLIMITED_CIDRS-$ALLOW_IPS}"
    ask_optional PAGESPEED_CIDRS "Extra unlimited IP ranges (CIDR, optional)" "Weitere unbegrenzte IP-Bereiche (CIDR, optional)" "$PAGESPEED_CIDRS"
    PAGESPEED_HOSTS="${SEO_PAGESPEED_UNLIMITED_HOSTS:-}"
    ask_optional PAGESPEED_HOSTS "Unlimited host names, e.g. your DynDNS name (optional)" \
      "Unbegrenzte Hostnamen, z.B. dein DynDNS-Name (optional)" "$PAGESPEED_HOSTS"
    ENV_TARGET="$ENV_FILE"
    [ "$DRY_RUN" = 1 ] && ENV_TARGET="$TMP/seo-crawler.env"
    (
      umask 077
      {
        echo "# Generated by install.sh (git-ignored; contains your API key, never commit it)"
        if [ "$DRY_RUN" = 1 ]; then
          echo "PAGESPEED_API_KEY=<hidden in dry-run>"
        else
          printf 'PAGESPEED_API_KEY=%s\n' "$PAGESPEED_KEY"
        fi
        echo "PAGESPEED_EXTERNAL_DAILY_LIMIT=$PAGESPEED_LIMIT"
        echo "PAGESPEED_UNLIMITED_CIDRS=$PAGESPEED_CIDRS"
        echo "PAGESPEED_UNLIMITED_HOSTS=$PAGESPEED_HOSTS"
      } >"$ENV_TARGET"
    )
    unset PAGESPEED_KEY
    if [ "$DRY_RUN" = 1 ]; then
      mkdir -p "$OUT_DIR"
      cp "$ENV_TARGET" "$OUT_DIR/seo-crawler.env"
      say "[dry-run] wrote $OUT_DIR/seo-crawler.env (key not included)" "[dry-run] geschrieben: $OUT_DIR/seo-crawler.env (ohne Key)"
    else
      chmod 600 "$ENV_FILE"
      say "wrote $ENV_FILE (mode 600)" "geschrieben: $ENV_FILE (Rechte 600)"
    fi
  else
    say "Without PageSpeed the Core Web Vitals rules are skipped; everything else works." \
      "Ohne PageSpeed werden die Core-Web-Vitals-Regeln übersprungen; alles andere läuft."
  fi
fi

echo
say "== Step 2: build and start the container" "== Schritt 2: Container bauen und starten"
if [ "$DRY_RUN" = 1 ]; then
  say "[dry-run] docker compose up --build -d" "[dry-run] docker compose up --build -d"
elif ! yesno "Build and (re)start the container now?" "Container jetzt bauen und (neu) starten?" "${SEO_REBUILD:-y}"; then
  say "Skipped. Later: docker compose up --build -d" "Übersprungen. Später: docker compose up --build -d"
else
  command -v docker >/dev/null 2>&1 || die "Docker is not installed." "Docker ist nicht installiert."
  DOCKER=(docker)
  if ! docker info >/dev/null 2>&1; then DOCKER=(sudo docker); fi
  "${DOCKER[@]}" compose version >/dev/null 2>&1 || die "'docker compose' (v2) is missing." "'docker compose' (v2) fehlt."
  "${DOCKER[@]}" compose up --build -d
  say "Waiting for the API on 127.0.0.1:$API_PORT ..." "Warte auf die API auf 127.0.0.1:$API_PORT ..."
  ok=0
  for _ in $(seq 1 45); do
    if curl -fsS -m 3 "http://127.0.0.1:$API_PORT/api/health" >/dev/null 2>&1; then
      ok=1
      break
    fi
    sleep 2
  done
  [ "$ok" = 1 ] || die "API did not become healthy. Check: docker compose logs" "API wurde nicht gesund. Prüfen: docker compose logs"
  say "API is healthy." "API ist gesund."
fi

if [ "$PROXY" = 3 ]; then
  echo
  say "Done. UI: http://127.0.0.1:$UI_PORT/   API: http://127.0.0.1:$API_PORT/api/health" \
    "Fertig. UI: http://127.0.0.1:$UI_PORT/   API: http://127.0.0.1:$API_PORT/api/health"
  exit 0
fi

# ---------------------------------------------------------------- Caddy
install_caddy() {
  echo
  say "== Step 3: Caddy" "== Schritt 3: Caddy"
  local p=$BASE_PATH addr=$DOMAIN hash=""
  [ "$PUBLIC_PORT" != 443 ] && addr="$DOMAIN:$PUBLIC_PORT"

  if [ "$USE_AUTH" = 1 ]; then
    if [ "$DRY_RUN" = 1 ]; then
      hash='$2a$14$REPLACE_WITH_OUTPUT_OF_caddy_hash-password'
    else
      command -v caddy >/dev/null 2>&1 || die "'caddy' not found (needed for 'caddy hash-password')." "'caddy' nicht gefunden (für 'caddy hash-password' nötig)."
      say "Enter the password for '$AUTH_USER' (typed here, hidden, not stored by this script):" \
        "Passwort für '$AUTH_USER' eingeben (wird hier verdeckt eingegeben, das Skript speichert es nicht):"
      hash="$(caddy hash-password)"
    fi
  fi

  local body="$TMP/caddy-body"
  {
    if [ -n "$ALLOW_IPS" ] && [ "$USE_AUTH" = 0 ]; then
      echo "    @denied not remote_ip $ALLOW_IPS"
      echo "    respond @denied 403"
    fi
    if [ "$USE_AUTH" = 1 ]; then
      if [ -n "$ALLOW_IPS" ]; then
        echo "    @needauth not remote_ip $ALLOW_IPS"
        echo "    basic_auth @needauth {"
      else
        echo "    basic_auth {"
      fi
      echo "        $AUTH_USER $hash"
      echo "    }"
    fi
    if [ "$p" = / ]; then
      echo "    handle /api/* {"
      echo "        reverse_proxy 127.0.0.1:$API_PORT {"
      echo "            flush_interval -1"
      echo "        }"
      echo "    }"
      echo "    handle {"
      echo "        reverse_proxy 127.0.0.1:$UI_PORT"
      echo "    }"
    else
      echo "    redir $p $p/ 308"
      echo "    handle $p/api/* {"
      echo "        uri strip_prefix $p"
      echo "        reverse_proxy 127.0.0.1:$API_PORT {"
      echo "            flush_interval -1"
      echo "        }"
      echo "    }"
      echo "    handle $p/* {"
      echo "        reverse_proxy 127.0.0.1:$UI_PORT"
      echo "    }"
    fi
  } >"$body"

  local block="$TMP/caddy-block"
  {
    echo "# BEGIN MANAGED booltools-seo-crawler"
    echo "$addr {"
    cat "$body"
    echo "}"
    echo "# END MANAGED booltools-seo-crawler"
  } >"$block"

  local cf=${SEO_CADDYFILE:-/etc/caddy/Caddyfile}
  if [ "$p" != / ] && yesno "Does $DOMAIN already have a site block in your Caddyfile (subpath must go INTO it)?" \
    "Hat $DOMAIN schon einen Site-Block im Caddyfile (der Unterpfad muss IN diesen Block)?" y; then
    local hb="$REPO_DIR/caddy-handles.conf"
    [ "$DRY_RUN" = 1 ] && hb="$OUT_DIR/caddy-handles.conf" && mkdir -p "$OUT_DIR"
    cp "$body" "$hb"
    say "Wrote $hb. Paste its contents into the existing '$DOMAIN { ... }' block, then:" \
      "$hb geschrieben. Inhalt in den bestehenden '$DOMAIN { ... }'-Block einfügen, dann:"
    echo "  sudo caddy validate --config $cf --adapter caddyfile && sudo systemctl reload caddy"
    return 0
  fi

  ask cf "Caddyfile path" "Pfad zum Caddyfile" "${SEO_CADDYFILE:-$cf}"
  if [ "$DRY_RUN" = 1 ]; then
    put_file "$block" "$cf.booltools-block"
    echo "  (would add/replace the managed block in $cf, validate and reload caddy)"
    return 0
  fi

  local bk
  bk="$(backup_file "$cf")"
  local new="$TMP/Caddyfile.new"
  if $SUDO test -e "$cf"; then
    $SUDO cat "$cf" | awk '
      /# BEGIN MANAGED booltools-seo-crawler/ {skip=1}
      !skip {print}
      /# END MANAGED booltools-seo-crawler/ {skip=0}' >"$new"
    printf '\n' >>"$new"
  else
    : >"$new"
  fi
  cat "$block" >>"$new"
  $SUDO install -D -m 644 "$new" "$cf"
  if $SUDO caddy validate --config "$cf" --adapter caddyfile; then
    $SUDO systemctl reload caddy
    say "Caddy reloaded." "Caddy neu geladen."
  else
    warn "Caddy validation failed, restoring the backup." "Caddy-Validierung fehlgeschlagen, Backup wird zurückgespielt."
    if [ -n "$bk" ]; then $SUDO cp -a "$bk" "$cf"; else $SUDO rm -f "$cf"; fi
    die "Restored $cf." "$cf wurde wiederhergestellt."
  fi
  if [ -n "$bk" ]; then say "Backup: $bk" "Backup: $bk"; fi
}

# ---------------------------------------------------------------- Apache
ROLLBACK_CMDS=()
apache_access_block() { # prints the Require/Auth lines for a Location
  if [ -n "$ACCESS_FILE" ]; then
    sed 's/^/    /' "$ACCESS_FILE"
    return 0
  fi
  if [ "$USE_AUTH" = 1 ]; then
    echo "    AuthType Basic"
    echo "    AuthName \"Restricted\""
    echo "    AuthUserFile $HTPASSWD_FILE"
    if [ -n "$ALLOW_IPS" ]; then
      echo "    <RequireAny>"
      echo "      Require ip $ALLOW_IPS"
      echo "      Require valid-user"
      echo "    </RequireAny>"
    else
      echo "    Require valid-user"
    fi
  elif [ -n "$ALLOW_IPS" ]; then
    echo "    Require ip $ALLOW_IPS"
  else
    echo "    Require all granted"
  fi
}

apache_proxy_rules() { # prints ProxyPass lines for $BASE_PATH
  local p=$BASE_PATH
  if [ "$p" = / ]; then
    echo "  ProxyPass        /api/ http://127.0.0.1:$API_PORT/api/ flushpackets=on"
    echo "  ProxyPassReverse /api/ http://127.0.0.1:$API_PORT/api/"
    echo "  ProxyPass        /     http://127.0.0.1:$UI_PORT/"
    echo "  ProxyPassReverse /     http://127.0.0.1:$UI_PORT/"
  else
    echo "  RedirectMatch 308 \"^$p\$\" \"$p/\""
    echo "  # API first (longer prefix): $p/api/* -> backend /api/*"
    echo "  ProxyPass        $p/api/ http://127.0.0.1:$API_PORT/api/ flushpackets=on"
    echo "  ProxyPassReverse $p/api/ http://127.0.0.1:$API_PORT/api/"
    echo "  # UI keeps the $p prefix (the image is built with BASE_PATH=$p)"
    echo "  ProxyPass        $p/ http://127.0.0.1:$UI_PORT$p/"
    echo "  ProxyPassReverse $p/ http://127.0.0.1:$UI_PORT$p/"
  fi
}

setup_htpasswd() {
  [ "$USE_AUTH" = 1 ] || return 0
  ask HTPASSWD_FILE "htpasswd file" "htpasswd-Datei" "${SEO_HTPASSWD_FILE:-/etc/apache2/.htpasswd-booltools-seo}"
  if [ "$DRY_RUN" = 1 ]; then
    echo "[dry-run] htpasswd [-c] $HTPASSWD_FILE $AUTH_USER   (prompts for the password, skipped if the user exists)"
    return 0
  fi
  if $SUDO test -e "$HTPASSWD_FILE" && $SUDO grep -q "^$AUTH_USER:" "$HTPASSWD_FILE"; then
    if ! yesno "User '$AUTH_USER' already exists in $HTPASSWD_FILE. Set a new password?" \
      "Benutzer '$AUTH_USER' existiert schon in $HTPASSWD_FILE. Neues Passwort setzen?" "${SEO_SET_PASSWORD:-n}"; then
      return 0
    fi
  fi
  command -v htpasswd >/dev/null 2>&1 || die "'htpasswd' not found. Install apache2-utils." "'htpasswd' fehlt. apache2-utils installieren."
  say "Enter the password for '$AUTH_USER' (asked by htpasswd, not seen by this script):" \
    "Passwort für '$AUTH_USER' eingeben (fragt htpasswd, das Skript sieht es nicht):"
  if $SUDO test -e "$HTPASSWD_FILE"; then
    $SUDO htpasswd "$HTPASSWD_FILE" "$AUTH_USER"
  else
    $SUDO htpasswd -c "$HTPASSWD_FILE" "$AUTH_USER"
  fi
}

apache_reload_or_rollback() { # apache_reload_or_rollback  (uses ROLLBACK_CMDS array)
  if [ "$DRY_RUN" = 1 ]; then
    echo "[dry-run] apache2ctl configtest && systemctl reload apache2"
    return 0
  fi
  if $SUDO apache2ctl configtest; then
    $SUDO systemctl reload apache2
    say "Apache reloaded." "Apache neu geladen."
  else
    warn "Apache configtest failed, rolling back." "Apache-Configtest fehlgeschlagen, Änderungen werden zurückgenommen."
    local c
    for c in "${ROLLBACK_CMDS[@]}"; do eval "$c" || true; done
    die "Rolled back. Nothing was reloaded." "Zurückgenommen. Es wurde nichts neu geladen."
  fi
}

APACHE_CSP=0 APACHE_MODSEC_FIX=0
apache_has_module() { $SUDO apache2ctl -M 2>/dev/null | grep -q "$1"; }

apache_extra_questions() {
  local modsec_default=${SEO_APACHE_MODSEC_FIX:-}
  if [ -z "$modsec_default" ]; then
    modsec_default=n
    [ "$DRY_RUN" = 0 ] && apache_has_module 'security[23]_module' && modsec_default=y
  fi
  yesno "ModSecurity: exempt the crawler API from rule 200002 (false 400 on JSON POSTs)?" \
    "ModSecurity: Crawler-API von Regel 200002 ausnehmen (falsches 400 bei JSON-POSTs)?" "$modsec_default" && APACHE_MODSEC_FIX=1
  yesno "Set an app specific Content-Security-Policy (needed if your server sends a strict global CSP; allows Google Fonts)?" \
    "Eigene Content-Security-Policy für die App setzen (nötig bei strenger globaler CSP; erlaubt Google Fonts)?" "${SEO_APACHE_CSP:-n}" && APACHE_CSP=1
  return 0
}

apache_location_extras() { # extra lines inside <Location base>, then extra Locations
  if [ "$APACHE_CSP" = 1 ]; then
    echo "    # The UI loads Inter / JetBrains Mono from Google Fonts"
    echo "    Header always set Content-Security-Policy \"default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline' https://fonts.googleapis.com; font-src 'self' data: https://fonts.gstatic.com; img-src 'self' data: https:; connect-src 'self'; frame-ancestors 'self'; form-action 'self'; base-uri 'self'; object-src 'none'\""
  fi
}

apache_modsec_block() { # apache_modsec_block API_PREFIX
  [ "$APACHE_MODSEC_FIX" = 1 ] || return 0
  echo "  # ModSecurity v3 flags valid browser JSON POSTs as 'Failed to parse request body'"
  echo "  # (rule 200002) and answers 400. Only this rule, only for the crawler API."
  echo "  <IfModule security3_module>"
  echo "    <Location \"$1\">"
  echo "      modsecurity_rules 'SecRuleRemoveById 200002'"
  echo "    </Location>"
  echo "  </IfModule>"
  echo "  <IfModule security2_module>"
  echo "    <Location \"$1\">"
  echo "      SecRuleRemoveById 200002"
  echo "    </Location>"
  echo "  </IfModule>"
}

install_apache() {
  echo
  say "== Step 3: Apache" "== Schritt 3: Apache"
  ROLLBACK_CMDS=()
  if [ "$DRY_RUN" = 0 ]; then
    command -v apache2ctl >/dev/null 2>&1 && command -v a2enmod >/dev/null 2>&1 ||
      die "Debian/Ubuntu style Apache (apache2ctl, a2enmod) not found. See $OUT_DIR after --dry-run for the config to place manually." \
        "Apache im Debian/Ubuntu-Stil (apache2ctl, a2enmod) nicht gefunden. Mit --dry-run entsteht die Config in $OUT_DIR zum manuellen Einsetzen."
  fi
  setup_htpasswd
  apache_extra_questions
  run_root a2enmod proxy proxy_http headers ssl rewrite alias
  if [ "$USE_AUTH" = 1 ]; then run_root a2enmod auth_basic authn_file authz_user; fi

  if [ "$BASE_PATH" = / ]; then
    apache_dedicated_vhost
  else
    echo
    say "A subpath lives inside an existing HTTPS vhost of $DOMAIN (Apache picks vhosts by host name)." \
      "Ein Unterpfad liegt in einem bestehenden HTTPS-VHost von $DOMAIN (Apache wählt VHosts nach Hostname)."
    if yesno "Is there an existing HTTPS vhost for $DOMAIN? (No = create a new dedicated vhost on the root path instead)" \
      "Gibt es einen bestehenden HTTPS-VHost für $DOMAIN? (Nein = stattdessen neuen eigenen VHost auf Root-Pfad)" y; then
      apache_subpath
    else
      die "Re-run and choose '/' as public path for a dedicated vhost." "Erneut starten und '/' als Pfad für einen eigenen VHost wählen."
    fi
  fi
}

apache_subpath() {
  local vhost conf define
  ask_required vhost "Path of the existing SSL vhost file" "Pfad der bestehenden SSL-VHost-Datei" \
    "${SEO_APACHE_VHOST:-/etc/apache2/sites-available/$DOMAIN-le-ssl.conf}"
  ask_required conf "Path for the generated config snippet" "Pfad für das erzeugte Config-Snippet" \
    "${SEO_APACHE_CONF:-/etc/apache2/conf-available/booltools-seo-crawler.conf}"
  define=${SEO_APACHE_DEFINE:-BOOLTOOLS_SEO_CRAWLER}

  local snippet="$TMP/apache-snippet.conf"
  {
    echo "# booltools-seo-crawler under $BASE_PATH (generated by install.sh)."
    echo "# Included from the SSL vhost of $DOMAIN between 'Define $define' and 'UnDefine $define'."
    echo "# Do NOT enable it with a2enconf: the IfDefine guard makes it a no-op outside that vhost."
    echo "<IfDefine $define>"
    echo "  ProxyPreserveHost On"
    echo "  ProxyTimeout 300"
    apache_proxy_rules
    echo "  <Location \"$BASE_PATH\">"
    apache_access_block
    echo "    RequestHeader set X-Forwarded-Proto \"https\""
    apache_location_extras
    echo "  </Location>"
    apache_modsec_block "$BASE_PATH/api"
    echo "</IfDefine>"
  } >"$snippet"

  local include
  include="$(printf '  # booltools-seo-crawler under %s\n  Define %s\n  IncludeOptional %s\n  UnDefine %s' "$BASE_PATH" "$define" "$conf" "$define")"

  if [ "$DRY_RUN" = 0 ] && $SUDO test -e "$conf"; then
    local conf_bk
    conf_bk="$(backup_file "$conf")"
    ROLLBACK_CMDS+=("$SUDO cp -a '$conf_bk' '$conf'")
    [ -n "$conf_bk" ] && say "Backup: $conf_bk" "Backup: $conf_bk"
  else
    ROLLBACK_CMDS+=("$SUDO rm -f '$conf'")
  fi
  put_file "$snippet" "$conf"
  if [ "$DRY_RUN" = 1 ]; then
    echo "[dry-run] would insert into the :443 block of $vhost:"
    echo "$include"
    apache_reload_or_rollback
    return 0
  fi
  $SUDO test -e "$vhost" || die "$vhost not found." "$vhost nicht gefunden."
  if $SUDO grep -qF "$conf" "$vhost"; then
    say "Include line already present in $vhost." "Include-Zeile steht schon in $vhost."
    if ! $SUDO grep -qE "^[[:space:]]*Define[[:space:]]+$define\b" "$vhost"; then
      warn "$vhost includes $conf without 'Define $define' around it; the IfDefine guard would disable it. Add:" \
        "$vhost bindet $conf ohne 'Define $define' ein; der IfDefine-Schutz würde ihn abschalten. Ergänzen:"
      echo "$include"
    fi
  else
    local bk new="$TMP/vhost.new"
    bk="$(backup_file "$vhost")"
    if $SUDO cat "$vhost" | awk -v inc="${include//$'\n'/\\n}" '
        /<VirtualHost/ {inblk=1; is443=($0 ~ /:443/)}
        inblk && /SSLEngine[ \t]+[Oo]n/ {is443=1}
        /<\/VirtualHost>/ { if (inblk && is443 && !done) {print inc; done=1} inblk=0 }
        {print}
        END { if (!done) exit 3 }' >"$new"; then
      $SUDO install -m 644 "$new" "$vhost"
      ROLLBACK_CMDS+=("$SUDO cp -a '$bk' '$vhost'")
    else
      warn "Could not find the :443 block automatically. Add this line inside it yourself:" \
        "Der :443-Block wurde nicht automatisch gefunden. Diese Zeile selbst darin einfügen:"
      echo "$include"
      return 0
    fi
    [ -n "$bk" ] && say "Backup: $bk" "Backup: $bk"
  fi
  apache_reload_or_rollback
}

apache_dedicated_vhost() {
  local name="$DOMAIN" avail=/etc/apache2/sites-available
  local cert="/etc/letsencrypt/live/$DOMAIN/fullchain.pem" key="/etc/letsencrypt/live/$DOMAIN/privkey.pem"
  local conf="$avail/booltools-seo-$name.conf" use_certbot=0

  if command -v certbot >/dev/null 2>&1 || [ "$DRY_RUN" = 1 ]; then
    yesno "Get the certificate for $DOMAIN with certbot (needs DNS for $DOMAIN -> this server, port 80 open)?" \
      "Zertifikat für $DOMAIN mit certbot holen (DNS von $DOMAIN muss auf diesen Server zeigen, Port 80 offen)?" y && use_certbot=1
  fi
  if [ "$use_certbot" = 0 ]; then
    ask_required cert "Certificate file (fullchain)" "Zertifikatsdatei (fullchain)" "$cert"
    ask_required key "Private key file" "Private-Key-Datei" "$key"
    if [ "$DRY_RUN" = 0 ]; then
      $SUDO test -r "$cert" || die "$cert is not readable." "$cert ist nicht lesbar."
      $SUDO test -r "$key" || die "$key is not readable." "$key ist nicht lesbar."
    fi
  fi

  local listen=""
  [ "$PUBLIC_PORT" != 443 ] && listen="Listen $PUBLIC_PORT"

  local redirect_target="https://%{HTTP_HOST}%{REQUEST_URI}"
  [ "$PUBLIC_PORT" != 443 ] && redirect_target="https://$DOMAIN:$PUBLIC_PORT%{REQUEST_URI}"

  gen_conf() { # gen_conf with_ssl(0|1)
    [ -n "$listen" ] && [ "$1" = 1 ] && echo "$listen"
    echo "<VirtualHost *:80>"
    echo "  ServerName $DOMAIN"
    echo "  RewriteEngine On"
    if [ "$1" = 1 ]; then
      echo "  RewriteCond %{REQUEST_URI} !^/\\.well-known/acme-challenge/"
      echo "  RewriteRule ^ $redirect_target [L,R=301]"
    fi
    echo "</VirtualHost>"
    if [ "$1" = 1 ]; then
      echo
      echo "<VirtualHost *:$PUBLIC_PORT>"
      echo "  ServerName $DOMAIN"
      echo "  SSLEngine On"
      echo "  SSLCertificateFile    $cert"
      echo "  SSLCertificateKeyFile $key"
      echo "  ProxyPreserveHost On"
      echo "  ProxyRequests Off"
      echo "  ProxyTimeout 300"
      apache_proxy_rules
      echo "  <Location \"/\">"
      apache_access_block
      echo "    RequestHeader set X-Forwarded-Proto \"https\""
      apache_location_extras
      echo "  </Location>"
      apache_modsec_block "/api"
      echo "</VirtualHost>"
    fi
  }

  ROLLBACK_CMDS+=("$SUDO a2dissite booltools-seo-$name >/dev/null 2>&1" "$SUDO rm -f '$conf'")

  if [ "$use_certbot" = 1 ]; then
    gen_conf 0 >"$TMP/vhost-http.conf"
    put_file "$TMP/vhost-http.conf" "$conf"
    run_root a2ensite "booltools-seo-$name"
    apache_reload_or_rollback
    if [ "$DRY_RUN" = 1 ]; then
      echo "[dry-run] certbot certonly --apache -d $DOMAIN"
    else
      $SUDO certbot certonly --apache -d "$DOMAIN" || die "certbot failed (DNS / port 80?)." "certbot fehlgeschlagen (DNS / Port 80?)."
    fi
  fi

  gen_conf 1 >"$TMP/vhost-full.conf"
  put_file "$TMP/vhost-full.conf" "$conf"
  run_root a2ensite "booltools-seo-$name"
  apache_reload_or_rollback
}

case "$PROXY" in
  1) install_caddy ;;
  2) install_apache ;;
esac

# ---------------------------------------------------------------- summary
echo
say "== Done" "== Fertig"
echo "  URL:  $SITE_URL$([ "$BASE_PATH" = / ] || printf '%s' "$BASE_PATH")/"
echo "  $(t 'Local check:' 'Lokale Prüfung:')"
echo "    curl -sS http://127.0.0.1:$API_PORT/api/health"
echo "    curl -I  http://127.0.0.1:$UI_PORT$([ "$BASE_PATH" = / ] && printf '/' || printf '%s/' "$BASE_PATH")"
say "  Then open the URL above and run a real crawl (progress bar, report, export)." \
  "  Danach die URL öffnen und einen echten Crawl starten (Fortschritt, Report, Export)."
if [ "$PROXY" = 2 ]; then
  say "  Note: with ModSecurity active, test a crawl (POST with JSON body) through Apache." \
    "  Hinweis: Bei aktivem ModSecurity einen Crawl (POST mit JSON-Body) über Apache testen."
fi
