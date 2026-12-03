FROM golang:1.23-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /letterduel ./cmd/letterduel

FROM alpine:3.22
RUN apk add --no-cache ca-certificates && mkdir -p /data
COPY --from=build /letterduel /letterduel
ENV PORT=8080
ENV LETTERDUEL_DB=/data/letterduel.db
EXPOSE 8080
ENTRYPOINT ["/letterduel"]
