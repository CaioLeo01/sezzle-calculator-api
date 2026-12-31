FROM golang:1.27.5-alpine3.25 AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN mkdir -p /out \
    && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/sezzle-calculator-api ./cmd/api

FROM alpine:3.25.1 AS runtime

RUN apk add --no-cache ca-certificates \
    && addgroup -S -g 10001 sezzle \
    && adduser -S -D -H -u 10001 -G sezzle sezzle

WORKDIR /app

COPY --from=build --chown=sezzle:sezzle /out/sezzle-calculator-api /usr/local/bin/sezzle-calculator-api
COPY --chown=sezzle:sezzle .env /app/.env
COPY --chown=sezzle:sezzle migrations /app/migrations

USER sezzle:sezzle

EXPOSE 7070

ENTRYPOINT ["/usr/local/bin/sezzle-calculator-api"]
