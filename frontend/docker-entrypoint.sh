#!/bin/sh

# Only emit whitelisted locale tags to avoid config.js injection from env values.
RUNTIME_DEFAULT_LOCALE=""
case "${DEFAULT_LOCALE:-}" in
  fr-FR|en-US) RUNTIME_DEFAULT_LOCALE="${DEFAULT_LOCALE}" ;;
esac

# Generate the runtime config file that injects env vars into the frontend
FILE_MB=${MAX_FILE_SIZE_MB:-50}

# China-only integrations (WeCom, DingTalk, Feishu, Yuque...) stay hidden unless
# SHOW_CHINA_INTEGRATIONS=true (frontend/src/config/hiddenFeatures.ts).
RUNTIME_SHOW_CHINA_INTEGRATIONS=false
case "${SHOW_CHINA_INTEGRATIONS:-}" in
  true|1|yes) RUNTIME_SHOW_CHINA_INTEGRATIONS=true ;;
esac

PUBLIC_SITE_URL="${PUBLIC_SITE_URL:-https://www.global-it-ss.com}"
DOCS_BASE_URL="${DOCS_BASE_URL:-https://www.global-it-ss.com/docs/}"

cat > /usr/share/nginx/html/config.js << EOF
window.__RUNTIME_CONFIG__ = {
  MAX_FILE_SIZE_MB: ${FILE_MB},
  DEFAULT_LOCALE: "${RUNTIME_DEFAULT_LOCALE}",
  PUBLIC_SITE_URL: "${PUBLIC_SITE_URL}",
  DOCS_BASE_URL: "${DOCS_BASE_URL}",
  SHOW_CHINA_INTEGRATIONS: ${RUNTIME_SHOW_CHINA_INTEGRATIONS}
};
EOF

# Render the nginx config: the whole site keeps the knowledge-base MAX_FILE_SIZE.
export MAX_FILE_SIZE=${FILE_MB}M
export APP_HOST=${APP_HOST:-app}
export APP_PORT=${APP_PORT:-8080}
export APP_SCHEME=${APP_SCHEME:-http}
envsubst '${MAX_FILE_SIZE} ${APP_HOST} ${APP_PORT} ${APP_SCHEME}' \
  < /etc/nginx/templates/default.conf.template > /etc/nginx/conf.d/default.conf

# Start nginx
exec nginx -g 'daemon off;'
