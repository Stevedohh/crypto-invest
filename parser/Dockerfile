FROM golang:1.24.11-alpine AS build

WORKDIR /src

RUN apk add --no-cache ca-certificates git

COPY parser/go.mod parser/go.sum ./
RUN go mod download

COPY parser/ ./

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o /out/arbitrage .

FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=build /out/arbitrage /app/arbitrage
COPY parser/config.yaml /app/config.yaml

RUN mkdir -p /app/logs

ENTRYPOINT ["/app/arbitrage"]
CMD ["--config", "/app/config.yaml"]


