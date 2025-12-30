package gate

import (
	"crypto-arbitrage/internal/exchange"

	"go.uber.org/zap"
)

type Factory struct{}

func NewFactory() *Factory {
	return &Factory{}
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
	return NewRestFuturesAdapter(), NewSocketAdapter(cfg)
}

var _ exchange.ExchangeFactory = (*Factory)(nil)
