# Build from the repository root with:
#   docker build --platform=linux/amd64 \
#     --build-arg WEBSITE_NGINX_PORT=8080 \
#     -t weknora-site website-docs
# No host Node.js installation or prebuilt static-site/ is required.
# WEBSITE_NGINX_PORT is written into default.conf at build time. The intranet
# platform starts `nginx; sleep infinity` and does not run docker-entrypoint.sh.
FROM node:24-bookworm-slim AS builder
RUN apt-get update \
    && apt-get install -y --no-install-recommends git \
    && rm -rf /var/lib/apt/lists/*
WORKDIR /build

# Install both locked dependency sets before copying source for layer caching.
COPY package.json package-lock.json ./
COPY landing/package.json landing/package-lock.json ./landing/
RUN npm run setup

COPY . .
# EN doc cross-links still being fixed; VPS deploy sets this to 1 via compose build-arg.
ARG WEKNORA_SKIP_SITE_LINK_CHECK=0
ENV WEKNORA_SKIP_SITE_LINK_CHECK=${WEKNORA_SKIP_SITE_LINK_CHECK}
# Baked into the prerendered landing (Espace pro, footer, etc.). Names kept from
# the former Next.js landing so docker-compose and the VPS .env stay unchanged.
ARG NEXT_PUBLIC_APP_URL=https://app.global-it-ss.com
ARG NEXT_PUBLIC_SITE_URL=https://www.global-it-ss.com
ENV NEXT_PUBLIC_APP_URL=${NEXT_PUBLIC_APP_URL}
ENV NEXT_PUBLIC_SITE_URL=${NEXT_PUBLIC_SITE_URL}
RUN npm run build

# Pin the runtime base. Do NOT switch back to floating `nginx:stable-alpine`:
# that tag is now Alpine 3.24+, which fails to start on intranet hosts with
# CentOS 7's kernel 3.10 and old libseccomp (the v0.7.0 frontend outage).
# This digest is nginx 1.30.3 / Alpine 3.23.5, the same base as the frontend
# image that still starts there. apk stays on the 3.23 repos.
FROM nginx:1.30.3-alpine@sha256:0d3b80406a13a767339fbe2f41406d6c7da727ab89cf8fae399e81f780f814d1 AS runtime
# Some deployment platforms wrap the startup command with /bin/bash -c.
RUN apk add --no-cache bash
# Baked into default.conf below. Entrypoint still honors a runtime override
# when it actually runs; the platform path does not.
ARG WEBSITE_NGINX_PORT=80
ENV WEBSITE_NGINX_PORT=${WEBSITE_NGINX_PORT}
COPY deploy/nginx.conf /etc/nginx/conf.d/default.conf
RUN mkdir -p /etc/nginx/templates \
    && sed 's/listen 80;/listen ${WEBSITE_NGINX_PORT};/' /etc/nginx/conf.d/default.conf \
      > /etc/nginx/templates/default.conf.template \
    && sed "s/listen 80;/listen ${WEBSITE_NGINX_PORT};/" /etc/nginx/conf.d/default.conf \
      > /etc/nginx/conf.d/default.conf.baked \
    && mv /etc/nginx/conf.d/default.conf.baked /etc/nginx/conf.d/default.conf \
    && grep -q "listen ${WEBSITE_NGINX_PORT};" /etc/nginx/conf.d/default.conf \
    && rm -rf /usr/share/nginx/html/*
COPY --from=builder /build/static-site/ /usr/share/nginx/html/
COPY docker-entrypoint.sh /docker-entrypoint.sh
RUN chmod +x /docker-entrypoint.sh
EXPOSE ${WEBSITE_NGINX_PORT}
ENTRYPOINT ["/docker-entrypoint.sh"]
