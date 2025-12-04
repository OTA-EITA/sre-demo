FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /sre-demo-api .

FROM alpine:3.18
RUN apk --no-cache add ca-certificates
COPY --from=builder /sre-demo-api /sre-demo-api
EXPOSE 8080
CMD ["/sre-demo-api"]
