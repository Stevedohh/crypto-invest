package gate

import (
	"time"

	"crypto-arbitrage/internal/domain"

	"go.uber.org/zap"
)

const (
	ExchangeName = "gate"

	SpotWSURL    = "wss://api.gateio.ws/ws/v4/"
	FuturesWSURL = "wss://fx-ws.gateio.ws/v4/ws/usdt"

	SpotAPIURL    = "https://api.gateio.ws/api/v4/spot/currency_pairs"
	FuturesAPIURL = "https://api.gateio.ws/api/v4/futures/usdt/contracts"

	SpotTickerChannel    = "spot.book_ticker"
	FuturesTickerChannel = "futures.book_ticker"
	SpotPingChannel      = "spot.ping"
	FuturesPingChannel   = "futures.ping"

	PingInterval = 15 * time.Second
)

type AdapterConfig struct {
	WSURL        string
	TickerChan   string
	PingChan     string
	ExchangeType domain.ExchangeType
	BufferSize   int
	Logger       *zap.Logger
}

func SpotConfig(bufferSize int) AdapterConfig {
	return AdapterConfig{
		WSURL:        SpotWSURL,
		TickerChan:   SpotTickerChannel,
		PingChan:     SpotPingChannel,
		ExchangeType: domain.Spot,
		BufferSize:   bufferSize,
	}
}

func FuturesConfig(bufferSize int) AdapterConfig {
	return AdapterConfig{
		WSURL:        FuturesWSURL,
		TickerChan:   FuturesTickerChannel,
		PingChan:     FuturesPingChannel,
		ExchangeType: domain.Futures,
		BufferSize:   bufferSize,
	}
}
