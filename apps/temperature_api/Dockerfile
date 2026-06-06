FROM golang:1.24-alpine AS builder


WORKDIR /app

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o temperature-api .


FROM alpine:latest
RUN apk --no-cache add ca-certificates

WORKDIR /root/
COPY --from=builder /app/temperature-api .

EXPOSE 8081

CMD ["./temperature-api"]
