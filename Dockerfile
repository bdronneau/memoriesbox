FROM --platform=$BUILDPLATFORM golang:1.27.5 AS builder

ARG TARGETOS
ARG TARGETARCH

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o bin/memoriesbox ./cmd/webapp \
 && CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -tags postgres -ldflags="-s -w" -o bin/migrate github.com/golang-migrate/migrate/v4/cmd/migrate

FROM scratch

ARG APP_VERSION=development

ENV APP_VERSION=$APP_VERSION
ENV MEMORIESBOX_API_ADDRESS=0.0.0.0
ENV ZONEINFO=/zoneinfo.zip

USER 2000:2000

EXPOSE 1080
ENTRYPOINT [ "/memoriesbox" ]

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=builder /usr/local/go/lib/time/zoneinfo.zip /zoneinfo.zip
COPY --from=builder /app/bin/migrate /usr/local/bin/migrate
COPY --from=builder /app/db/migrations /opt/migrations
COPY --from=builder /app/bin/memoriesbox /memoriesbox
