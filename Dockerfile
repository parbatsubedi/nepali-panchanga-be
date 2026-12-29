FROM golang:1.26 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /api ./cmd/api

FROM debian:trixie-slim
# pdftoppm and pdfinfo, to read an uploaded panchanga; ca-certificates, to verify
# Gmail, Google and Firebase over TLS.
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates poppler-utils tzdata && rm -rf /var/lib/apt/lists/* \
    && useradd --system --uid 65532 app && install -d -o app /data
ENV DATA_DIR=/data
USER app
COPY --from=build /api /api
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s CMD ["/api", "-healthcheck"]
ENTRYPOINT ["/api"]
