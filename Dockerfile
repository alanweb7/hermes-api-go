FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/hermes-api-go ./cmd/api

FROM alpine:3.21
RUN adduser -D app
USER app
WORKDIR /home/app
COPY --from=builder /out/hermes-api-go /usr/local/bin/hermes-api-go
EXPOSE 8080
CMD ["hermes-api-go"]
