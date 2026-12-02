FROM node:22.19-alpine

ARG ALPINE_MIRROR=https://mirrors.aliyun.com/alpine
RUN sed -i "s#https://dl-cdn.alpinelinux.org/alpine#${ALPINE_MIRROR}#g" /etc/apk/repositories \
    && apk add --no-cache ca-certificates wget \
    && addgroup -g 101 -S app \
    && adduser -u 100 -S -G app app

WORKDIR /app
COPY agent-runtime/package.json agent-runtime/package-lock.json /app/agent-runtime/
RUN npm ci --omit=dev --ignore-scripts \
      --prefix /app/agent-runtime \
      --registry=https://registry.npmmirror.com
COPY agent-runtime/agent-runtime.mjs /app/agent-runtime/agent-runtime.mjs
COPY yingce-agent/server.mjs yingce-agent/session-admission.mjs yingce-agent/run-directories.mjs /app/

ENV NODE_ENV=production
USER app
EXPOSE 8081
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
  CMD wget -qO- http://127.0.0.1:8081/healthz >/dev/null || exit 1

CMD ["node", "server.mjs"]
