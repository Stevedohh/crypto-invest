package gate

import (
	"log"
	"strconv"

	"crypto-arbitrage/internal/domain"
	"crypto-arbitrage/internal/exchange"
	"crypto-arbitrage/internal/exchange/wsconn"

	jsoniter "github.com/json-iterator/go"
)

type TickerHandler struct {
	channel      string
	exchangeType domain.ExchangeType
	output       *exchange.OutputChannel
}

func NewTickerHandler(channel string, exchangeType domain.ExchangeType, output *exchange.OutputChannel) *TickerHandler {
	return &TickerHandler{
		channel:      channel,
		exchangeType: exchangeType,
		output:       output,
	}
}

func (h *TickerHandler) Channel() string {
	return h.channel
}

func (h *TickerHandler) Handle(data []byte) error {
	var msg WSMessage
	if err := jsoniter.Unmarshal(data, &msg); err != nil {
		return err
	}

	var result BookTickerResult
	if err := jsoniter.Unmarshal(msg.Result, &result); err != nil {
		return err
	}

	bid, err := strconv.ParseFloat(result.BestBidPrice, 64)
	if err != nil {
		log.Printf("gate %s: parse bid error: %v", h.exchangeType, err)
		return err
	}

	ask, err := strconv.ParseFloat(result.BestAskPrice, 64)
	if err != nil {
		log.Printf("gate %s: parse ask error: %v", h.exchangeType, err)
		return err
	}

	ticker := domain.Ticker{
		Symbol:       NormalizeSymbol(result.Symbol),
		Exchange:     ExchangeName,
		ExchangeType: h.exchangeType,
		Bid:          bid,
		Ask:          ask,
		Timestamp:    result.Timestamp,
	}

	if !h.output.Send(ticker) {
		log.Printf("gate %s: buffer full, dropped ticker for %s", h.exchangeType, ticker.Symbol)
	}

	return nil
}

var _ wsconn.MessageHandler = (*TickerHandler)(nil)
