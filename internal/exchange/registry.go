package exchange

import "go.uber.org/zap"

type ExchangeFactory interface {
	Name() string
	CreateSpotAdapters(bufferSize int, logger *zap.Logger) (SymbolProvider, PriceStreamAdapter)
	CreateFuturesAdapters(bufferSize int, logger *zap.Logger) (SymbolProvider, PriceStreamAdapter)
}

type ExchangeSettings struct {
	SpotEnabled    bool
	FuturesEnabled bool
}

type Registry struct {
	factories map[string]ExchangeFactory
}

func NewRegistry() *Registry {
	return &Registry{
		factories: make(map[string]ExchangeFactory),
	}
}

func (r *Registry) Register(f ExchangeFactory) {
	r.factories[f.Name()] = f
}

func (r *Registry) GetAdapters(settings map[string]ExchangeSettings, bufferSize int, logger *zap.Logger) (
	[]SymbolProvider, []PriceStreamAdapter,
) {
	var symbols []SymbolProvider
	var streams []PriceStreamAdapter

	for name, factory := range r.factories {
		cfg, ok := settings[name]
		if !ok {
			continue
		}

		if cfg.SpotEnabled {
			sp, sa := factory.CreateSpotAdapters(bufferSize, logger)
			if sp != nil && sa != nil {
				symbols = append(symbols, sp)
				streams = append(streams, sa)
			}
		}

		if cfg.FuturesEnabled {
			sp, sa := factory.CreateFuturesAdapters(bufferSize, logger)
			if sp != nil && sa != nil {
				symbols = append(symbols, sp)
				streams = append(streams, sa)
			}
		}
	}

	return symbols, streams
}
