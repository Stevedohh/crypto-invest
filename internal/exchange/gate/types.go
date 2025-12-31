package gate

import jsoniter "github.com/json-iterator/go"

type SpotCurrencyPair struct {
	ID          string `json:"id"`
	Base        string `json:"base"`
	Quote       string `json:"quote"`
	TradeStatus string `json:"trade_status"`
}

type SpotTicker struct {
	CurrencyPair string `json:"currency_pair"`
	QuoteVolume  string `json:"quote_volume"`
	HighestBid   string `json:"highest_bid"`
	LowestAsk    string `json:"lowest_ask"`
}

type FuturesContract struct {
	Name        string  `json:"name"`
	InDelisting bool    `json:"in_delisting"`
	TradeSize   float64 `json:"trade_size"`
}

type WSMessage struct {
	Time    int64               `json:"time"`
	Channel string              `json:"channel"`
	Event   string              `json:"event"`
	Result  jsoniter.RawMessage `json:"result"`
}

type SpotBookTickerResult struct {
	Timestamp    int64  `json:"t"`
	Symbol       string `json:"s"`
	BestBidPrice string `json:"b"`
	BestBidSize  string `json:"B"`
	BestAskPrice string `json:"a"`
	BestAskSize  string `json:"A"`
}

type FuturesBookTickerResult struct {
	Symbol       string `json:"s"`
	BestBidPrice string `json:"b"`
	BestBidSize  int64  `json:"B"`
	BestAskPrice string `json:"a"`
	BestAskSize  int64  `json:"A"`
	Timestamp    int64  `json:"t"`
}
