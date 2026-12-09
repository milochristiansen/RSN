FROM golang:1.26-alpine3.22 AS build-go

WORKDIR /App

# Cache module downloads separately from the source tree.
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# modernc.org/sqlite is pure Go, so no C toolchain is needed.
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o server.bin

########################################################################################################################

FROM alpine:3.22

# Needed for HTTPS feed fetches, Google OIDC discovery, and Web Push.
RUN apk add --no-cache ca-certificates tzdata

RUN addgroup -S -g 10001 app && adduser -S -D -H -u 10001 -G app app

WORKDIR /App

COPY --from=build-go /App/server.bin .

# The SQLite database lives on a volume owned by the runtime user.
RUN mkdir -p /data && chown app:app /data

USER app

EXPOSE 8080

ENTRYPOINT ["/App/server.bin"]
