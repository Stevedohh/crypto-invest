package kucoin

import (
	"context"
	"net/http"

	"crypto-arbitrage/internal/domain"

	jsoniter "github.com/json-iterator/go"
)

type FuturesRestAdapter struct {
	minVolume float64
}

func NewFuturesRestAdapter(minVolume float64) *FuturesRestAdapter {
	return &FuturesRestAdapter{
		minVolume: minVolume,
	}
}

func (a *FuturesRestAdapter) Exchange() string {
	return ExchangeName
}

func (a *FuturesRestAdapter) Type() domain.ExchangeType {
	return domain.Futures
}

func (a *FuturesRestAdapter) FetchSymbols(ctx context.Context) ([]string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, FuturesAPIURL, nil)
	if err != nil {
		return nil, err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	var response FuturesContractsResponse
	if err := jsoniter.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, err
	}

	symbols := make([]string, 0, len(response.Data))
	for _, c := range response.Data {
		if c.Status == "Open" && c.TurnoverOf24h >= a.minVolume {
			symbols = append(symbols, NormalizeFuturesSymbol(c.Symbol))
		}
	}

	return symbols, nil
}
