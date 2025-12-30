package kucoin

import (
	"context"
	"net/http"

	"crypto-arbitrage/internal/domain"

	jsoniter "github.com/json-iterator/go"
)

type RestAdapter struct {
	exchangeType domain.ExchangeType
	apiURL       string
	minVolume    float64 // minimum 24h volume filter for futures
}

func NewRestSpotAdapter() *RestAdapter {
	return &RestAdapter{
		exchangeType: domain.Spot,
		apiURL:       SpotAPIURL,
	}
}

func NewRestFuturesAdapter(minVolume float64) *RestAdapter {
	return &RestAdapter{
		exchangeType: domain.Futures,
		apiURL:       FuturesAPIURL,
		minVolume:    minVolume,
	}
}

func (a *RestAdapter) Exchange() string {
	return ExchangeName
}

func (a *RestAdapter) Type() domain.ExchangeType {
	return a.exchangeType
}

func (a *RestAdapter) FetchSymbols(ctx context.Context) ([]string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.apiURL, nil)
	if err != nil {
		return nil, err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	if a.exchangeType == domain.Spot {
		return a.parseSpotSymbols(resp)
	}
	return a.parseFuturesSymbols(resp)
}

func (a *RestAdapter) parseSpotSymbols(resp *http.Response) ([]string, error) {
	var response SpotSymbolsResponse
	if err := jsoniter.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, err
	}

	symbols := make([]string, 0, len(response.Data))
	for _, s := range response.Data {
		if s.EnableTrading {
			symbols = append(symbols, NormalizeSpotSymbol(s.Symbol))
		}
	}

	return symbols, nil
}

func (a *RestAdapter) parseFuturesSymbols(resp *http.Response) ([]string, error) {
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
