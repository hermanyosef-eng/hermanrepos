FROM golang:1.27.5-alpine AS build
WORKDIR /src
COPY go.* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server ./cmd

FROM alpine:3.25
# font-droid-nonlatin: huruf Jepang dan Mandarin di E-Receipt dan laporan PDF.
RUN apk add --no-cache ca-certificates tzdata font-droid-nonlatin && adduser -D -u 10001 app \
 && mkdir -p /data/logs /data/evidence && chown app /data/logs /data/evidence
WORKDIR /app
COPY --from=build /out/server /app/server
USER app
CMD ["/app/server"]
