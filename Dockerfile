FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o xmas26 ./cmd/server

FROM scratch
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /app/xmas26 /xmas26
ENV DB_PATH=/data/xmas26.db FIGURINES_PATH=/data/figurines ORGA_CODE_PATH=/data/code-orga.txt
EXPOSE 8080
ENTRYPOINT ["/xmas26"]
