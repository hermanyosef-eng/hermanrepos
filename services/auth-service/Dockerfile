FROM golang:1.27.5-alpine AS build
WORKDIR /src
COPY go.* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server ./cmd

FROM alpine:3.25
RUN apk add --no-cache ca-certificates tzdata tesseract-ocr tesseract-ocr-data-ind && adduser -D -u 10001 app \
 && mkdir -p /data/uploads /data/kyc /data/logs && chown app /data/uploads /data/kyc /data/logs && chmod 700 /data/kyc
WORKDIR /app
COPY --from=build /out/server /app/server
USER app
CMD ["/app/server"]
