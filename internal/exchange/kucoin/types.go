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

type SpotTickersResponse struct {
	Code string          `json:"code"`
	Data SpotTickersData `json:"data"`
}

type SpotTickersData struct {
	Ticker []SpotTickerInfo `json:"ticker"`
}

type SpotTickerInfo struct {
	Symbol   string `json:"symbol"`
	VolValue string `json:"volValue"`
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

type WSMessage struct {
	T string              `json:"T"`
	D jsoniter.RawMessage `json:"d"`
}

type WSSpotTickerData struct {
	Symbol       string `json:"s"`
	Direction    string `json:"S"`
	BestBidPrice string `json:"b"`
	BestBidSize  string `json:"B"`
	BestAskPrice string `json:"a"`
	BestAskSize  string `json:"A"`
	Timestamp    int64  `json:"M"`
}

type WSFuturesTickerData struct {
	Symbol       string  `json:"s"`
	Direction    string  `json:"S"`
	BestBidPrice string  `json:"b"`
	BestBidSize  float64 `json:"B"`
	BestAskPrice string  `json:"a"`
	BestAskSize  float64 `json:"A"`
	Timestamp    int64   `json:"M"`
}
