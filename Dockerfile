
FROM golang:1.25 as builder

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download && go mod verify

COPY . .

RUN CGO_ENABLED=0 go build -ldflags="-extldflags=-static -s -w" -o smtpSesRelay

FROM alpine:latest

COPY --from=builder /src/smtpSesRelay /smtpSesRelay

ENTRYPOINT ["/smtpSesRelay"]