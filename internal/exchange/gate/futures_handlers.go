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

type FuturesTickerHandler struct {
	sink   *exchange.TickerSink
	logger *zap.Logger
}

func NewFuturesTickerHandler(logger *zap.Logger) *FuturesTickerHandler {
	return &FuturesTickerHandler{
		logger: logger,
	}
}

func (h *FuturesTickerHandler) SetSink(sink *exchange.TickerSink) {
	h.sink = sink
}

func (h *FuturesTickerHandler) Channel() string {
	return FuturesTickerChannel
}

func (h *FuturesTickerHandler) Handle(data []byte) error {
	var msg WSMessage
	if err := jsoniter.Unmarshal(data, &msg); err != nil {
		return err
	}

	var result FuturesBookTickerResult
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
	ticker.ExchangeType = domain.Futures
	ticker.Bid = bid
	ticker.Ask = ask
	ticker.Timestamp = result.Timestamp

	if h.sink != nil && !h.sink.Push(ticker) {
		pool.PutTicker(ticker)
	}

	return nil
}

var _ wsconn.MessageHandler = (*FuturesTickerHandler)(nil)
