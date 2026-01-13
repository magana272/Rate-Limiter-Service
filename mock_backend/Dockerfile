FROM golang:1.24-alpine AS builder

WORKDIR /app
COPY main.go .
RUN CGO_ENABLED=0 GOOS=linux go build -o /mock_backend main.go

FROM alpine:latest
COPY --from=builder /mock_backend /mock_backend
EXPOSE 9001
CMD ["/mock_backend"]
