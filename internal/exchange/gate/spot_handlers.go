package gate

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
	return SpotTickerChannel
}

func (h *SpotTickerHandler) Handle(data []byte) error {
	var msg WSMessage
	if err := jsoniter.Unmarshal(data, &msg); err != nil {
		return err
	}

	var result SpotBookTickerResult
	if err := jsoniter.Unmarshal(msg.Result, &result); err != nil {
		return err
	}

	bid, err := strconv.ParseFloat(result.BestBidPrice, 64)
	if err != nil {
		return err
	}

	ask, err := strconv.ParseFloat(result.BestAskPrice, 64)
	if err != nil {
		return err
	}

	ticker := pool.GetTicker()
	ticker.Symbol = NormalizeSymbol(result.Symbol)
	ticker.Exchange = ExchangeName
	ticker.ExchangeType = domain.Spot
	ticker.Bid = bid
	ticker.Ask = ask
	ticker.Timestamp = result.Timestamp

	if h.sink != nil && !h.sink.Push(ticker) {
		pool.PutTicker(ticker)
	}

	return nil
}

var _ wsconn.MessageHandler = (*SpotTickerHandler)(nil)
