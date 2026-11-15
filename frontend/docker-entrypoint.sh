#!/bin/sh

# Only emit whitelisted locale tags to avoid config.js injection from env values.
RUNTIME_DEFAULT_LOCALE=""
case "${DEFAULT_LOCALE:-}" in
  fr-FR|en-US) RUNTIME_DEFAULT_LOCALE="${DEFAULT_LOCALE}" ;;
esac

# Generate the runtime config file that injects env vars into the frontend
FILE_MB=${MAX_FILE_SIZE_MB:-50}
SKILL_MB=${MAX_SKILL_BUNDLE_SIZE_MB:-256}
if [ "$SKILL_MB" -lt "$FILE_MB" ] 2>/dev/null; then
  SKILL_MB=$FILE_MB
fi
if [ "$SKILL_MB" -gt 512 ] 2>/dev/null; then
  SKILL_MB=512
fi

# China-only integrations stay hidden unless SHOW_CHINA_INTEGRATIONS=true
# (frontend/src/config/hiddenFeatures.ts). None is left in the code; the
# switch is kept for compatibility.
RUNTIME_SHOW_CHINA_INTEGRATIONS=false
case "${SHOW_CHINA_INTEGRATIONS:-}" in
  true|1|yes) RUNTIME_SHOW_CHINA_INTEGRATIONS=true ;;
esac

PUBLIC_SITE_URL="${PUBLIC_SITE_URL:-https://www.global-it-ss.com}"
DOCS_BASE_URL="${DOCS_BASE_URL:-https://www.global-it-ss.com/docs/}"

cat > /usr/share/nginx/html/config.js << EOF
window.__RUNTIME_CONFIG__ = {
  MAX_FILE_SIZE_MB: ${FILE_MB},
  MAX_SKILL_BUNDLE_SIZE_MB: ${SKILL_MB},
  DEFAULT_LOCALE: "${RUNTIME_DEFAULT_LOCALE}",
  PUBLIC_SITE_URL: "${PUBLIC_SITE_URL}",
  DOCS_BASE_URL: "${DOCS_BASE_URL}",
  SHOW_CHINA_INTEGRATIONS: ${RUNTIME_SHOW_CHINA_INTEGRATIONS}
};
EOF

# Render the nginx config.
# Two limits are injected separately: the whole site keeps the knowledge-base
# MAX_FILE_SIZE, and only the two skill-zip upload collection routes are raised
# to MAX_SKILL_BUNDLE_SIZE (not /install, PATCH or other sub-paths). A single
# site-wide limit would let every upload endpoint accept a skill-bundle-sized body.
export MAX_FILE_SIZE=${FILE_MB}M
export MAX_SKILL_BUNDLE_SIZE=${SKILL_MB}M
export APP_HOST=${APP_HOST:-app}
export APP_PORT=${APP_PORT:-8080}
export APP_SCHEME=${APP_SCHEME:-http}
envsubst '${MAX_FILE_SIZE} ${MAX_SKILL_BUNDLE_SIZE} ${APP_HOST} ${APP_PORT} ${APP_SCHEME}' \
  < /etc/nginx/templates/default.conf.template > /etc/nginx/conf.d/default.conf

# Start nginx
exec nginx -g 'daemon off;'
