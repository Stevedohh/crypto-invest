# Crypto System

High-performance cryptocurrency arbitrage detection system in Go. Connects to Gate.io and KuCoin exchanges via WebSockets, normalizes ticker data, and detects cross-exchange price spreads in real-time using a pipeline architecture with worker-based parallelism.

## Build

```bash
go build -o arbitrage ./cmd/arbitrage
```

## Run

```bash
./arbitrage --config config.yaml
```

## Architecture

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              PRODUCERS (Goroutines)                         │
│  ┌───────────────────────────────┐   ┌───────────────────────────────┐      │
│  │          Gate.io              │   │           KuCoin              │      │
│  │  ┌─────────┐   ┌─────────┐    │   │   ┌─────────┐   ┌─────────┐   │      │
│  │  │  Spot   │   │ Futures │    │   │   │  Spot   │   │ Futures │   │      │
│  │  │ Socket  │   │ Socket  │    │   │   │ Socket  │   │ Socket  │   │      │
│  │  └────┬────┘   └────┬────┘    │   │   └────┬────┘   └────┬────┘   │      │
│  └───────┼─────────────┼─────────┘   └────────┼─────────────┼────────┘      │
└──────────┼─────────────┼──────────────────────┼─────────────┼───────────────┘
           │             │                      │             │
           ▼             ▼                      ▼             ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                     MAIN CHANNEL (buffered chan Ticker)                     │
└───────────────────────────────────┬─────────────────────────────────────────┘
                                    │
                                    ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                          ROUTER / DISTRIBUTOR                               │
│                     hash(symbol) % numWorkers → worker[i]                   │
└────┬──────────┬──────────┬──────────┬──────────┬──────────┬────────────────┘
     │          │          │          │          │          │
     ▼          ▼          ▼          ▼          ▼          ▼
┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐
│Worker 0 │ │Worker 1 │ │Worker 2 │ │Worker 3 │ │Worker 4 │ │Worker N │
│ state   │ │ state   │ │ state   │ │ state   │ │ state   │ │ state   │
└────┬────┘ └────┬────┘ └────┬────┘ └────┬────┘ └────┬────┘ └────┬────┘
     │          │          │          │          │          │
     └──────────┴──────────┴──────────┴──────────┴──────────┘
                                    │
                                    ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                     ALERT CHANNEL (chan ArbitrageSpread)                    │
└───────────────────────────────────┬─────────────────────────────────────────┘
                                    │
                                    ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                            OUTPUT CONSUMER                                  │
│               (logger, webhook, terminal display, etc.)                     │
└─────────────────────────────────────────────────────────────────────────────┘
```

## Configuration

Edit `config.yaml`:

```yaml
num_workers: 16
main_channel_buffer: 100000
worker_chan_buffer: 10000
alert_chan_buffer: 1000
min_spread_percent: 0.1
max_spread_percent: 1.5
symbol_poll_interval: 10m
min_volume_24h: 200000

gate:
  spot_enabled: true
  futures_enabled: true

kucoin:
  spot_enabled: true
  futures_enabled: true
```

## Project Structure

```
cmd/
    arbitrage/
        main.go
internal/
    config/
        config.go
    domain/
        types.go
    exchange/
        adapter.go
        gate/
            rest_spot.go
            rest_futures.go
            socket_spot.go
            socket_futures.go
            types.go
        kucoin/
            rest_spot.go
            rest_futures.go
            socket_spot.go
            socket_futures.go
            types.go
    pipeline/
        router.go
        worker.go
        pipeline.go
    output/
        console.go
        logger.go
pkg/
    websocket/
        client.go
```

## Spread Detection

The system detects arbitrage opportunities by:

1. Collecting real-time ticker data from all exchanges (gate:spot, gate:futures, kucoin:spot, kucoin:futures)
2. Finding highest bid (best sell price) and lowest ask (best buy price) across exchanges
3. If highest bid > lowest ask on different exchanges → profitable spread exists
4. Calculating spread percentage: `((bid - ask) / ask) * 100`
