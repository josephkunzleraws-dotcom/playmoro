FROM golang:1.23-bookworm AS build
WORKDIR /src
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 go build -o /shadow ./cmd/shadow

FROM alpine:3.22
RUN apk add --no-cache ca-certificates tzdata
COPY --from=build /shadow /shadow
ENV PORT=8080
EXPOSE 8080
ENTRYPOINT ["/shadow"]
