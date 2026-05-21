FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -o /pharmacy-api-gateway ./cmd/server

FROM scratch
COPY --from=builder /pharmacy-api-gateway /pharmacy-api-gateway
EXPOSE 8080
ENTRYPOINT ["/pharmacy-api-gateway"]
