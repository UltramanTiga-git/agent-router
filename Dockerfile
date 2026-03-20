FROM golang:1.22-alpine AS builder
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download || true
COPY . .
RUN go build -o /out/agent-router ./cmd

FROM alpine:3.20
WORKDIR /app
COPY --from=builder /out/agent-router /app/agent-router
COPY plugins /app/plugins
EXPOSE 8080
CMD ["/app/agent-router"]
