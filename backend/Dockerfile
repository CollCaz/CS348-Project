FROM golang:1.27.5-alpine AS tooling
WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./

FROM node:26.15.1-bookworm-slim AS frontend
WORKDIR /frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

FROM tooling AS build
RUN CGO_ENABLED=0 go build -o /server ./cmd/server \
    && CGO_ENABLED=0 go build -o /seed-admin ./cmd/seed-admin \
    && CGO_ENABLED=0 go build -o /seed-demo ./cmd/seed-demo

FROM alpine:3.24 AS app
COPY --from=build /server /usr/local/bin/server
COPY --from=build /seed-admin /usr/local/bin/seed-admin
COPY --from=build /seed-demo /usr/local/bin/seed-demo
COPY --from=frontend /frontend/dist /web
USER nobody
EXPOSE 8080
CMD ["server"]
