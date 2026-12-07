FROM golang:1.27.3 AS build
WORKDIR /src
COPY go.mod go.sum ./
COPY . .
RUN CGO_ENABLED=0 go build -o /out/api ./cmd/api
RUN CGO_ENABLED=0 go build -o /out/worker ./cmd/worker

FROM debian:bookworm-slim AS api
COPY --from=build /out/api /api
EXPOSE 8080
ENTRYPOINT ["/api"]

FROM debian:bookworm-slim AS worker
COPY --from=build /out/worker /worker
ENTRYPOINT ["/worker"]

# launch.json maps the host repo onto /src so a breakpoint opens the file on your machine.
# Port 2345 is Delve. Port 8080 is the API, and it stays closed until you attach and press Continue.
FROM golang:1.27.3 AS debug
WORKDIR /src
RUN go install github.com/go-delve/delve/cmd/dlv@latest
COPY . .
EXPOSE 8080 2345
ENTRYPOINT ["dlv", "debug", "./cmd/api", "--headless", "--listen=:2345", "--api-version=2", "--accept-multiclient"]