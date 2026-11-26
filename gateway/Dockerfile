FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -o /out/comfyui-gateway ./cmd/comfyui-gateway

FROM alpine:3.23
RUN addgroup -S gateway && adduser -S -G gateway gateway
COPY --from=build /out/comfyui-gateway /usr/local/bin/comfyui-gateway
USER gateway
EXPOSE 8799
ENTRYPOINT ["/usr/local/bin/comfyui-gateway"]
