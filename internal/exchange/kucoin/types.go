package kucoin

import jsoniter "github.com/json-iterator/go"

type SpotSymbolsResponse struct {
	Code string       `json:"code"`
	Data []SpotSymbol `json:"data"`
}

type SpotSymbol struct {
	Symbol        string `json:"symbol"`
	BaseCurrency  string `json:"baseCurrency"`
	QuoteCurrency string `json:"quoteCurrency"`
	EnableTrading bool   `json:"enableTrading"`
}

type FuturesContractsResponse struct {
	Code string            `json:"code"`
	Data []FuturesContract `json:"data"`
}

type FuturesContract struct {
	Symbol        string  `json:"symbol"`
	BaseCurrency  string  `json:"baseCurrency"`
	QuoteCurrency string  `json:"quoteCurrency"`
	Status        string  `json:"status"`
	TurnoverOf24h float64 `json:"turnoverOf24h"`
	MarketStage   string  `json:"marketStage"`
}

type WSTickerMessage struct {
	T string              `json:"T"` // message type (e.g., "ticker.SPOT")
	D jsoniter.RawMessage `json:"d"` // ticker data
}

type WSTickerDataResult struct {
	Symbol       string  `json:"s"` // symbol
	Direction    string  `json:"S"` // direction
	BestBidPrice string  `json:"b"` // best bid price
	BestBidSize  float64 `json:"B"` // best bid size
	BestAskPrice string  `json:"a"` // best ask price
	BestAskSize  float64 `json:"A"` // best ask size
	Timestamp    int64   `json:"M"` // timestamp in milliseconds
}
