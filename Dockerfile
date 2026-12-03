FROM golang:1.27.3 AS build
WORKDIR /src
COPY go.mod go.sum ./
COPY . .
RUN CGO_ENABLED=0 go build -o /out/api ./cmd/api

FROM debian:bookworm-slim
COPY --from=build /out/api /api
EXPOSE 8080
ENTRYPOINT ["/api"]
