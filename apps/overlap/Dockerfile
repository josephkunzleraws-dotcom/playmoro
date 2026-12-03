FROM node:22-bookworm AS web
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci
COPY index.html vite.config.js ./
COPY src ./src
RUN npm run build

FROM golang:1.27-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY --from=web /src/cmd/overlap/dist ./cmd/overlap/dist
RUN CGO_ENABLED=0 go build -o /overlap ./cmd/overlap

FROM alpine:3.22
RUN apk add --no-cache ca-certificates && mkdir -p /data
COPY --from=build /overlap /overlap
ENV PORT=8080
ENV OVERLAP_DB=/data/overlap.db
EXPOSE 8080
ENTRYPOINT ["/overlap"]
