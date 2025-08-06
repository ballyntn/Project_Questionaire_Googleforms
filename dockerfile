
FROM ubuntu:25.04

FROM golang:1.24.3

WORKDIR /app

COPY . .

RUN go build -o api

EXPOSE 6767

CMD ["./api"]
