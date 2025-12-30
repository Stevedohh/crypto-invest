package kucoin

import (
	"time"

	"crypto-arbitrage/internal/domain"

	"go.uber.org/zap"
)

const (
	ExchangeName = "kucoin"

	SpotWSURL    = "wss://x-push-spot.kucoin.com"
	FuturesWSURL = "wss://x-push-futures.kucoin.com"

	SpotAPIURL    = "https://api.kucoin.com/api/v2/symbols"
	FuturesAPIURL = "https://api-futures.kucoin.com/api/v1/contracts/active"

	SpotTickerType    = "ticker.SPOT"
	FuturesTickerType = "ticker.FUTURES"

	SpotTradeType    = "SPOT"
	FuturesTradeType = "FUTURES"

	PingInterval   = 30 * time.Second
	SubscribeDelay = 10 * time.Millisecond
)

type AdapterConfig struct {
	WSURL        string
	TickerType   string
	TradeType    string
	ExchangeType domain.ExchangeType
	BufferSize   int
	Logger       *zap.Logger
}

func SpotConfig(bufferSize int) AdapterConfig {
	return AdapterConfig{
		WSURL:        SpotWSURL,
		TickerType:   SpotTickerType,
		TradeType:    SpotTradeType,
		ExchangeType: domain.Spot,
		BufferSize:   bufferSize,
	}
}

func FuturesConfig(bufferSize int) AdapterConfig {
	return AdapterConfig{
		WSURL:        FuturesWSURL,
		TickerType:   FuturesTickerType,
		TradeType:    FuturesTradeType,
		ExchangeType: domain.Futures,
		BufferSize:   bufferSize,
	}
}
