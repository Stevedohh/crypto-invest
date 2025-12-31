package kucoin

import (
	"strconv"

	"crypto-arbitrage/internal/domain"
	"crypto-arbitrage/internal/exchange"
	"crypto-arbitrage/internal/exchange/wsconn"
	"crypto-arbitrage/internal/pkg/pool"

	jsoniter "github.com/json-iterator/go"
	"go.uber.org/zap"
)

type SpotTickerHandler struct {
	sink   *exchange.TickerSink
	logger *zap.Logger
}

func NewSpotTickerHandler(logger *zap.Logger) *SpotTickerHandler {
	return &SpotTickerHandler{
		logger: logger,
	}
}

func (h *SpotTickerHandler) SetSink(sink *exchange.TickerSink) {
	h.sink = sink
}

func (h *SpotTickerHandler) Channel() string {
	return SpotTickerType
}

func (h *SpotTickerHandler) Handle(data []byte) error {
	var msg WSMessage
	if err := jsoniter.Unmarshal(data, &msg); err != nil {
		return err
	}

	var tickerData WSSpotTickerData
	if err := jsoniter.Unmarshal(msg.D, &tickerData); err != nil {
		return err
	}

	bid, err := strconv.ParseFloat(tickerData.BestBidPrice, 64)
	if err != nil {
		return err
	}

	ask, err := strconv.ParseFloat(tickerData.BestAskPrice, 64)
	if err != nil {
		return err
	}

	ticker := pool.GetTicker()
	ticker.Symbol = NormalizeSpotSymbol(tickerData.Symbol)
	ticker.Exchange = ExchangeName
	ticker.ExchangeType = domain.Spot
	ticker.Bid = bid
	ticker.Ask = ask
	ticker.Timestamp = tickerData.Timestamp / 1000

	if h.sink != nil && !h.sink.Push(ticker) {
		pool.PutTicker(ticker)
	}

	return nil
}

var _ wsconn.MessageHandler = (*SpotTickerHandler)(nil)
