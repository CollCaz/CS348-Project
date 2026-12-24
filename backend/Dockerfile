FROM golang:1.27.5-alpine AS tooling
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .

FROM tooling AS build
RUN CGO_ENABLED=0 go build -o /server ./cmd/server

FROM alpine:3.24 AS app
COPY --from=build /server /usr/local/bin/server
USER nobody
EXPOSE 8080
CMD ["server"]
