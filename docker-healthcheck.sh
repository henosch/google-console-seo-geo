#!/bin/sh
# Loopback HTTP port of the API (independent of HTTPS/certificates).
port=$(cat /tmp/seo-health 2>/dev/null || echo 9913)
wget -qO /dev/null "http://127.0.0.1:$port/api/health"
