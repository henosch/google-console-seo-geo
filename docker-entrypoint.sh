#!/bin/sh
# Starts the Go API and the Astro web UI. Runs as root only long enough to read
# the configuration and fix volume permissions, then drops to the "app" user.
set -eu

DEFAULT_ENV=/app/config/default.env
TMP_ENV="${TMPDIR:-/tmp}/seo-env.$$"

# load_env FILE OVERRIDE: exports KEY=value lines without executing the file.
# OVERRIDE=0 sets only variables that are still unset.
load_env() {
  [ -f "$1" ] || return 0
  tr -d '\r' <"$1" >"$TMP_ENV"
  while IFS= read -r line || [ -n "$line" ]; do
    line=${line#"${line%%[![:space:]]*}"}
    case $line in '' | '#'*) continue ;; esac
    line=${line#export }
    case $line in *=*) ;; *) continue ;; esac
    key=${line%%=*}
    value=${line#*=}
    case $key in '' | [0-9]* | *[!A-Za-z0-9_]*) echo "config: ignoring invalid line in $1" >&2; continue ;; esac
    case $value in
      \"*\") value=${value#\"}; value=${value%\"} ;;
      \'*\') value=${value#\'}; value=${value%\'} ;;
      *) value=${value%%[[:space:]]#*}; value=${value%"${value##*[![:space:]]}"} ;;
    esac
    if [ "$2" = 0 ]; then
      eval "isset=\${$key+x}"
      [ -n "$isset" ] && continue
    fi
    export "$key=$value"
  done <"$TMP_ENV"
  rm -f "$TMP_ENV"
}

custom=""
for f in "${CUSTOM_ENV_FILE:-}" /app/config/custom.env /app/data/custom.env; do
  if [ -n "$f" ] && [ -f "$f" ]; then custom=$f; break; fi
done
if [ -n "$custom" ]; then
  load_env "$custom" 1
  echo "config: $DEFAULT_ENV + $custom"
else
  echo "config: $DEFAULT_ENV (no custom.env found)"
fi
load_env "$DEFAULT_ENV" 0

PORT=${PORT:-9911}
HTTP_PORT=${HTTP_PORT:-9980}
WEB_PORT=${WEB_PORT:-9912}
INTERNAL_PORT=${INTERNAL_PORT:-9913}
for p in "$PORT" "$HTTP_PORT" "$WEB_PORT" "$INTERNAL_PORT"; do
  case $p in '' | *[!0-9]*) echo "config: invalid port '$p'" >&2; exit 1 ;; esac
done
if [ "$(printf '%s\n' "$PORT" "$HTTP_PORT" "$WEB_PORT" "$INTERNAL_PORT" | sort -u | wc -l)" != 4 ]; then
  echo "config: PORT, HTTP_PORT, WEB_PORT and INTERNAL_PORT must differ" >&2; exit 1
fi

# HTTPS from an existing certbot certificate (mounted /etc/letsencrypt).
if [ -n "${LETSENCRYPT_DOMAIN:-}" ] && [ -z "${TLS_CERT_FILE:-}" ]; then
  case $LETSENCRYPT_DOMAIN in *[!A-Za-z0-9.-]*) echo "config: invalid LETSENCRYPT_DOMAIN" >&2; exit 1 ;; esac
  TLS_CERT_FILE=/etc/letsencrypt/live/$LETSENCRYPT_DOMAIN/fullchain.pem
  TLS_KEY_FILE=/etc/letsencrypt/live/$LETSENCRYPT_DOMAIN/privkey.pem
fi
# Certificate files are often readable by root only: copy them for the app
# user and re-copy when they change (renewals).
TLS_DIR=/tmp/seo-tls
sync_certs() {
  [ -n "${SRC_CERT:-}" ] || return 0
  if [ ! -r "$SRC_CERT" ] || [ ! -r "$SRC_KEY" ]; then
    echo "tls: cannot read $SRC_CERT / $SRC_KEY" >&2
    return 1
  fi
  if ! cmp -s "$SRC_CERT" "$TLS_DIR/cert.pem" || ! cmp -s "$SRC_KEY" "$TLS_DIR/key.pem"; then
    mkdir -p "$TLS_DIR"
    cp "$SRC_CERT" "$TLS_DIR/cert.pem.new" && cp "$SRC_KEY" "$TLS_DIR/key.pem.new"
    chmod 600 "$TLS_DIR"/*.new
    [ "$(id -u)" = 0 ] && chown app:app "$TLS_DIR" "$TLS_DIR"/*.new
    mv "$TLS_DIR/cert.pem.new" "$TLS_DIR/cert.pem" && mv "$TLS_DIR/key.pem.new" "$TLS_DIR/key.pem"
    echo "tls: certificate loaded from $SRC_CERT"
  fi
}
SRC_CERT=""
SRC_KEY=""
if [ -n "${TLS_CERT_FILE:-}" ] && [ -n "${TLS_KEY_FILE:-}" ] && [ -z "${ACME_DOMAINS:-}" ]; then
  SRC_CERT=$TLS_CERT_FILE
  SRC_KEY=$TLS_KEY_FILE
  sync_certs || exit 1
  export TLS_CERT_FILE=$TLS_DIR/cert.pem TLS_KEY_FILE=$TLS_DIR/key.pem
else
  unset TLS_CERT_FILE TLS_KEY_FILE
fi
if [ -n "${ACME_DOMAINS:-}" ]; then
  export ACME_CACHE_DIR=${ACME_CACHE_DIR:-$(dirname "${DB_PATH:-/app/data/data.db}")/acme}
fi

# BASE_PATH is applied at start: the frontend is built with a placeholder.
base=${BASE_PATH:-/}
case $base in *[!A-Za-z0-9._~/-]*) echo "config: invalid BASE_PATH '$base'" >&2; exit 1 ;; esac
base="/${base#/}"
while [ "${base%/}" != "$base" ]; do base=${base%/}; done
export BASE_PATH="${base:-/}"

rm -rf /app/web/dist
cp -a /app/web/dist.template /app/web/dist
grep -rl "__SEO_BASE_PATH__" /app/web/dist | while IFS= read -r f; do
  sed -i -e "s#/__SEO_BASE_PATH__/#${base}/#g" -e "s#/__SEO_BASE_PATH__#${base:-/}#g" "$f"
done

scheme=http
{ [ -n "${TLS_CERT_FILE:-}" ] || [ -n "${ACME_DOMAINS:-}" ]; } && scheme=https
echo "$INTERNAL_PORT" >/tmp/seo-health
export PORT HTTP_PORT WEB_PORT INTERNAL_PORT WEB_URL="http://127.0.0.1:$WEB_PORT"

run_as_app=""
if [ "$(id -u)" = 0 ]; then
  db_dir=$(dirname "${DB_PATH:-/app/data/data.db}")
  mkdir -p "$db_dir"
  chown -R app:app "$db_dir" /app/web/dist
  [ -n "${ACME_CACHE_DIR:-}" ] && mkdir -p "$ACME_CACHE_DIR" && chown app:app "$ACME_CACHE_DIR"
  run_as_app="su-exec app"
fi

echo "serving $scheme on container port $PORT, base path $BASE_PATH"
cd /app
$run_as_app ./server &
GO_PID=$!
cd /app/web/dist
# The UI listens only inside the container; the Go server forwards to it.
PORT=$WEB_PORT HOST=127.0.0.1 API_URL="http://127.0.0.1:$INTERNAL_PORT" $run_as_app node server/entry.mjs &
WEB_PID=$!

stopping=0
trap 'stopping=1; kill -TERM $GO_PID $WEB_PID 2>/dev/null || true' TERM INT
# Exit as soon as either process ends, so Docker can restart the container.
ticks=0
while kill -0 "$GO_PID" 2>/dev/null && kill -0 "$WEB_PID" 2>/dev/null; do
  sleep 2 &
  wait $! || true
  ticks=$((ticks + 1))
  # Hourly: pick up renewed certificates (the server reloads changed files).
  if [ "$ticks" -ge 1800 ]; then ticks=0; sync_certs || true; fi
done
kill -TERM "$GO_PID" "$WEB_PID" 2>/dev/null || true
wait "$GO_PID" 2>/dev/null || true
wait "$WEB_PID" 2>/dev/null || true
[ "$stopping" = 1 ] && exit 0
echo "a process exited unexpectedly" >&2
exit 1
