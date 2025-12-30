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

func (f *Factory) CreateSpotAdapters(bufferSize int, logger *zap.Logger) (exchange.SymbolProvider, exchange.PriceStreamAdapter) {
	cfg := SpotConfig(bufferSize)
	cfg.Logger = logger
	return NewRestSpotAdapter(), NewSocketAdapter(cfg)
}

func (f *Factory) CreateFuturesAdapters(bufferSize int, logger *zap.Logger) (exchange.SymbolProvider, exchange.PriceStreamAdapter) {
	cfg := FuturesConfig(bufferSize)
	cfg.Logger = logger
	return NewRestFuturesAdapter(f.minVolume), NewSocketAdapter(cfg)
}

var _ exchange.ExchangeFactory = (*Factory)(nil)
