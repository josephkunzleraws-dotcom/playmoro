FROM node:22-bookworm AS overlap-web
WORKDIR /src
COPY apps/overlap/package.json apps/overlap/package-lock.json ./
RUN npm ci
COPY apps/overlap/index.html apps/overlap/vite.config.js ./
COPY apps/overlap/src ./src
RUN npm run build

FROM golang:1.27-bookworm AS overlap-build
WORKDIR /src
COPY apps/overlap/go.mod apps/overlap/go.sum ./
RUN go mod download
COPY apps/overlap/cmd ./cmd
COPY apps/overlap/internal ./internal
COPY --from=overlap-web /src/cmd/overlap/dist ./cmd/overlap/dist
RUN CGO_ENABLED=0 go build -o /overlap ./cmd/overlap

FROM golang:1.27-bookworm AS shadow-build
WORKDIR /src
COPY apps/shadow/go.mod ./
COPY apps/shadow ./
RUN CGO_ENABLED=0 go build -o /shadow ./cmd/shadow

FROM node:22-bookworm AS kingdom-web
WORKDIR /src
COPY apps/kingdom/package.json apps/kingdom/package-lock.json ./
RUN npm ci
COPY apps/kingdom/index.html apps/kingdom/vite.config.js ./
COPY apps/kingdom/src ./src
RUN npm run build

FROM golang:1.27-bookworm AS edge-build
WORKDIR /src
COPY apps/playmoro/go.mod ./
COPY apps/playmoro ./
COPY --from=kingdom-web /src/dist/. ./site/web/
RUN CGO_ENABLED=0 go build -o /edge ./cmd/edge

FROM alpine:3.22
RUN apk add --no-cache ca-certificates tzdata && mkdir -p /data
COPY --from=overlap-build /overlap /overlap
COPY --from=shadow-build /shadow /shadow
COPY --from=edge-build /edge /edge
COPY apps/playmoro/entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh
ENV PORT=8080
EXPOSE 8080
ENTRYPOINT ["/entrypoint.sh"]
