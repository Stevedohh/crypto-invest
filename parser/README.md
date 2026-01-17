# Crypto System

High-performance cryptocurrency arbitrage detection system in Go. Connects to Gate.io and KuCoin exchanges via WebSockets, normalizes ticker data, and detects cross-exchange price spreads in real-time using a pipeline architecture with worker-based parallelism.

## Build

```bash
cd parser
go build -o arbitrage .
```

## Run

```bash
cd parser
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
worker_chan_buffer: 1048576
alert_chan_buffer: 10000
batch_size: 512
min_spread_percent: 0.1
max_spread_percent: 100
symbol_poll_interval: 10m
min_volume_24h: 200000
table_max_rows: 50
table_ttl: 30s

gate:
  spot_enabled: true
  futures_enabled: true

kucoin:
  spot_enabled: true
  futures_enabled: true
```

## Project Structure

```
parser/
    main.go
    config.yaml
    config/
    domain/
    exchange/
    output/
    pipeline/
    pkg/
```

## Spread Detection

The system detects arbitrage opportunities by:

1. Collecting real-time ticker data from all exchanges (gate:spot, gate:futures, kucoin:spot, kucoin:futures)
2. Finding highest bid (best sell price) and lowest ask (best buy price) across exchanges
3. If highest bid > lowest ask on different exchanges → profitable spread exists
4. Calculating spread percentage: `((bid - ask) / ask) * 100`
