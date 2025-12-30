package exchange

import (
	"sync"

	"crypto-arbitrage/internal/domain"
)

type SymbolNormalizer func(raw string) string

type SymbolDenormalizer func(normalized string) string

type TickerEmitter func(ticker domain.Ticker)

type OutputChannel struct {
	ch      chan domain.Ticker
	dropped uint64
	mu      sync.Mutex
}

func NewOutputChannel(bufferSize int) *OutputChannel {
	return &OutputChannel{
		ch: make(chan domain.Ticker, bufferSize),
	}
}

func (o *OutputChannel) Send(ticker domain.Ticker) bool {
	select {
	case o.ch <- ticker:
		return true
	default:
		o.mu.Lock()
		o.dropped++
		o.mu.Unlock()
		return false
	}
}

func (o *OutputChannel) Chan() <-chan domain.Ticker {
	return o.ch
}

func (o *OutputChannel) Dropped() uint64 {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.dropped
}

func (o *OutputChannel) Close() {
	close(o.ch)
}

type ExchangeInfo struct {
	Name         string
	ExchangeType domain.ExchangeType
}

type SubscriptionConfig struct {
	Channel        string // subscription channel name (e.g., "ticker", "orderbook")
	BatchSize      int    // number of symbols to subscribe in one request (0 = one by one)
	SubscribeDelay int    // delay between subscribe requests in milliseconds
}
