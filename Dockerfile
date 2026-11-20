# syntax=docker/dockerfile:1

FROM graphstack/dozerdb:5.26.3.0 AS neo4j
RUN mkdir -p /backups
ADD --chmod=0444 --checksum=sha256:00810aaeac9127b4ae696c49055ccd07eb39850ed8df9c357cb1a2bb9c32b71e \
    https://media.githubusercontent.com/media/dsma-org/konda/765e13faf145d1b3655bb5bf68549d48cc826276/dump/basedb.dump \
    /backups/basedb.dump

FROM node:22-bookworm-slim AS frontend
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run build

FROM golang:1.23-bookworm AS backend
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=frontend /src/web/static/generated-frontend/ ./web/static/generated-frontend/
RUN CGO_ENABLED=0 go build -o /out/konda .

FROM debian:bookworm-slim
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates poppler-utils \
    && rm -rf /var/lib/apt/lists/* \
    && install -d -o 10001 -g 10001 /app /app/tmp-workspaces
COPY --from=backend /out/konda /usr/local/bin/konda
WORKDIR /app
ENV HOME=/app
USER 10001:10001
EXPOSE 5050
ENTRYPOINT ["konda"]
