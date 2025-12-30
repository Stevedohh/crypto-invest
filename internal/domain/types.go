package domain

type ExchangeType string

const (
	Spot    ExchangeType = "spot"
	Futures ExchangeType = "futures"
)

type Ticker struct {
	Symbol       string
	Exchange     string
	ExchangeType ExchangeType
	Bid          float64
	Ask          float64
	Timestamp    int64
}

type ExchangeKey struct {
	Exchange     string
	ExchangeType ExchangeType
}

type ArbitrageSpread struct {
	Symbol           string
	BuyExchange      ExchangeKey
	SellExchange     ExchangeKey
	BuyPrice         float64
	SellPrice        float64
	SpreadPercentage float64
	Timestamp        int64
}
