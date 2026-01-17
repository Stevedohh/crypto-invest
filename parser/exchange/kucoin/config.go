package kucoin

import (
	"time"

	"crypto-arbitrage/domain"

	"go.uber.org/zap"
)

const (
	ExchangeName = "kucoin"

	ProSpotWSURL    = "wss://x-push-spot.kucoin.com"
	ProFuturesWSURL = "wss://x-push-futures.kucoin.com"

	ClassicFuturesTokenURL = "https://api-futures.kucoin.com/api/v1/bullet-public"

	SpotAPIURL        = "https://api.kucoin.com/api/v2/symbols"
	SpotTickersAPIURL = "https://api.kucoin.com/api/v1/market/allTickers"
	FuturesAPIURL     = "https://api-futures.kucoin.com/api/v1/contracts/active"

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
	Logger       *zap.Logger
}

func SpotConfig() AdapterConfig {
	return AdapterConfig{
		WSURL:        ProSpotWSURL,
		TickerType:   SpotTickerType,
		TradeType:    SpotTradeType,
		ExchangeType: domain.Spot,
	}
}

func FuturesConfig() AdapterConfig {
	return AdapterConfig{
		WSURL:        ProFuturesWSURL,
		TickerType:   FuturesTickerType,
		TradeType:    FuturesTradeType,
		ExchangeType: domain.Futures,
	}
}
