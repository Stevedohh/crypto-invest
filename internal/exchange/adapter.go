package exchange

import (
	"context"

	"crypto-arbitrage/internal/domain"
)

type SymbolProvider interface {
	Exchange() string
	Type() domain.ExchangeType
	FetchSymbols(ctx context.Context) ([]string, error)
}

type StreamAdapter interface {
	Exchange() string
	Type() domain.ExchangeType
	Connect(ctx context.Context) error
	Close() error
}

type TickerStreamAdapter interface {
	StreamAdapter
	Subscribe(symbols []string) error
	Unsubscribe(symbols []string) error
	Stream() <-chan domain.Ticker
}

type MultiChannelAdapter interface {
	StreamAdapter
	SubscribeChannel(channel string, symbols []string) error
	UnsubscribeChannel(channel string, symbols []string) error
}

type PriceStreamAdapter = TickerStreamAdapter
