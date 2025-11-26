# Build stage
FROM golang:1.24.2-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
COPY *.go ./

RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o off-lviv .

# Run stage
FROM alpine:latest

# Install ca-certificates for HTTPS requests
RUN apk --no-cache add ca-certificates tzdata
ENV TZ=Europe/Kyiv

WORKDIR /root/
COPY --from=builder /app/off-lviv .

EXPOSE 8080
CMD ["./off-lviv"]
