# Build stage
FROM golang:1.24 AS builder
WORKDIR /app
COPY . .
RUN make build

# Runtime stage
FROM gcr.io/distroless/base-debian12
COPY --from=builder /app/bin/server /server
COPY config/config.yaml /config/config.yaml
EXPOSE 50051 2112
ENTRYPOINT ["/server"]
