package gate

import jsoniter "github.com/json-iterator/go"

type SpotCurrencyPair struct {
	ID          string `json:"id"`
	Base        string `json:"base"`
	Quote       string `json:"quote"`
	TradeStatus string `json:"trade_status"`
}

type FuturesContract struct {
	Name        string `json:"name"`
	InDelisting bool   `json:"in_delisting"`
}

type WSMessage struct {
	Time    int64               `json:"time"`
	Channel string              `json:"channel"`
	Event   string              `json:"event"`
	Result  jsoniter.RawMessage `json:"result"`
}

type BookTickerResult struct {
	Timestamp    int64   `json:"t"`
	Symbol       string  `json:"s"`
	BestBidPrice string  `json:"b"`
	BestBidSize  float64 `json:"B"`
	BestAskPrice string  `json:"a"`
	BestAskSize  float64 `json:"A"`
}
