FROM golang:1.25.3-alpine AS builder

ARG TARGETOS
ARG SERVICE_NAME
ARG TARGETARCH=arm64

WORKDIR /build

COPY go.mod go.sum ./

COPY pkg/ ./pkg/

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -p 2 -ldflags="-s -w" -o app ./cmd/${SERVICE_NAME}/main.go

FROM alpine:latest

WORKDIR /root/

ARG SERVICE_NAME

COPY --from=builder /build/app .
COPY --from=builder /build/.env .env

RUN chmod +x ./app

COPY --from=builder /build/cmd/${SERVICE_NAME}/configs ./configs

CMD ["./app"]