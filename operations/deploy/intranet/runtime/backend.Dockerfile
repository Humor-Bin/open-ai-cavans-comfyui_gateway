FROM node:22.19-alpine

ARG ALPINE_MIRROR=https://mirrors.aliyun.com/alpine
RUN sed -i "s#https://dl-cdn.alpinelinux.org/alpine#${ALPINE_MIRROR}#g" /etc/apk/repositories \
    && apk add --no-cache ca-certificates tzdata wget ffmpeg \
    && addgroup -g 101 -S app \
    && adduser -u 100 -S -G app app

WORKDIR /app
ENV GIN_MODE=release
ENV CANVAS_BACKEND_ADDR=:8080
ENV CANVAS_BACKEND_DATA_DIR=/data

RUN mkdir -p /data && chown -R app:app /data
COPY bin/yingce-backend /usr/local/bin/yingce-backend
COPY bin/migrate-schema /usr/local/bin/migrate-schema
COPY bin/migrate-sqlite-postgres /usr/local/bin/migrate-sqlite-postgres
COPY plugin-packages /app/plugin-packages
COPY agent-runtime/package.json agent-runtime/package-lock.json /app/backend/agent-runtime/pi/
RUN npm ci --omit=dev --ignore-scripts \
      --prefix /app/backend/agent-runtime/pi \
      --registry=https://registry.npmmirror.com \
    && cp /app/backend/agent-runtime/pi/node_modules/.package-lock.json /tmp/pi-package-lock.json 2>/dev/null || true
COPY agent-runtime/agent-runtime.mjs /app/backend/agent-runtime/pi/agent-runtime.mjs

USER app
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=3s --start-period=30s --retries=3 \
  CMD wget -qO- http://127.0.0.1:8080/api/health/ready >/dev/null || exit 1

CMD ["yingce-backend"]
