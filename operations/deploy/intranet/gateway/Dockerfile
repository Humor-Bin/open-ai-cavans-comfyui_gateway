FROM alpine:3.22

ARG ALPINE_MIRROR=https://mirrors.aliyun.com/alpine
RUN sed -i "s#https://dl-cdn.alpinelinux.org/alpine#${ALPINE_MIRROR}#g" /etc/apk/repositories \
    && apk add --no-cache ca-certificates wget \
    && addgroup -S app \
    && adduser -S app -G app

WORKDIR /app
COPY bin/comfyui-gateway /usr/local/bin/comfyui-gateway
COPY workflows /workflows

USER app
EXPOSE 8799
HEALTHCHECK --interval=10s --timeout=3s --start-period=10s --retries=12 \
  CMD wget -qO- http://127.0.0.1:8799/health >/dev/null || exit 1

ENTRYPOINT ["comfyui-gateway"]
