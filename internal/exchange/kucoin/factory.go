package kucoin

import (
	"crypto-arbitrage/internal/exchange"

	"go.uber.org/zap"
)

type Factory struct {
	minVolume float64
}

func NewFactory(minVolume float64) *Factory {
	return &Factory{
		minVolume: minVolume,
	}
}

func (f *Factory) Name() string {
	return ExchangeName
}

func (f *Factory) CreateSpotAdapters(logger *zap.Logger) (exchange.SymbolProvider, exchange.PriceStreamAdapter) {
	cfg := SpotConfig()
	cfg.Logger = logger
	return NewSpotRestAdapter(f.minVolume), NewSocketAdapter(cfg)
}

func (f *Factory) CreateFuturesAdapters(logger *zap.Logger) (exchange.SymbolProvider, exchange.PriceStreamAdapter) {
	cfg := FuturesConfig()
	cfg.Logger = logger
	return NewFuturesRestAdapter(f.minVolume), NewSocketAdapter(cfg)
}

var _ exchange.ExchangeFactory = (*Factory)(nil)
