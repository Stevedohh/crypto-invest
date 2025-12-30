package kucoin

import (
	"log"
	"strconv"

	"crypto-arbitrage/internal/domain"
	"crypto-arbitrage/internal/exchange"
	"crypto-arbitrage/internal/exchange/wsconn"

	jsoniter "github.com/json-iterator/go"
)

type SymbolNormalizerFunc func(string) string

type TickerHandler struct {
	tickerType      string
	exchangeType    domain.ExchangeType
	output          *exchange.OutputChannel
	normalizeSymbol SymbolNormalizerFunc
}

func NewTickerHandler(
	tickerType string,
	exchangeType domain.ExchangeType,
	output *exchange.OutputChannel,
	normalizer SymbolNormalizerFunc,
) *TickerHandler {
	return &TickerHandler{
		tickerType:      tickerType,
		exchangeType:    exchangeType,
		output:          output,
		normalizeSymbol: normalizer,
	}
}

func (h *TickerHandler) Channel() string {
	return h.tickerType
}

func (h *TickerHandler) Handle(data []byte) error {
	var msg WSTickerMessage
	if err := jsoniter.Unmarshal(data, &msg); err != nil {
		return err
	}

	var result WSTickerDataResult
	if err := jsoniter.Unmarshal(msg.D, &result); err != nil {
		return err
	}

	bid, err := strconv.ParseFloat(result.BestBidPrice, 64)
	if err != nil {
		log.Printf("kucoin %s: parse bid error: %v", h.exchangeType, err)
		return err
	}

	ask, err := strconv.ParseFloat(result.BestAskPrice, 64)
	if err != nil {
		log.Printf("kucoin %s: parse ask error: %v", h.exchangeType, err)
		return err
	}

	timestamp := result.Timestamp / 1000

	ticker := domain.Ticker{
		Symbol:       h.normalizeSymbol(result.Symbol),
		Exchange:     ExchangeName,
		ExchangeType: h.exchangeType,
		Bid:          bid,
		Ask:          ask,
		Timestamp:    timestamp,
	}

	if !h.output.Send(ticker) {
		log.Printf("kucoin %s: buffer full, dropped ticker for %s", h.exchangeType, ticker.Symbol)
	}

	return nil
}

var _ wsconn.MessageHandler = (*TickerHandler)(nil)
